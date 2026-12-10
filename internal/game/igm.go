package game

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pridkett/doorgames-common/door"
)

type igmPlace struct {
	line        int
	command     string
	description string
}

func (g *Game) igmRegistry() ([]string, []igmPlace, error) {
	path := g.gamedir("3rdparty.lrd")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	lines := splitLines(data)
	var places []igmPlace
	for i := 0; i+1 < len(lines); i++ {
		command := strings.TrimSpace(lines[i])
		if command != "" && !strings.HasPrefix(command, ";") {
			places = append(places, igmPlace{i, command, lines[i+1]})
			i++
		}
	}
	return lines, places, nil
}

func (g *Game) igmPlaces() []igmPlace {
	if g.Settings.NoIGMsAllowed {
		return nil
	}
	_, places, err := g.igmRegistry()
	if err != nil {
		g.fatalf("Unable to read Other Places: %v", err)
	}
	return places
}

// igmCommand parses the command and optional whitespace-separated arguments
// in 3rdparty.lrd. Quoting permits spaces in the executable path.
func (g *Game) igmCommand(line, mode string, ctx context.Context) (*exec.Cmd, error) {
	var path string
	var args []string
	if strings.HasPrefix(line, "\"") {
		quoted, err := strconv.QuotedPrefix(line)
		if err != nil {
			return nil, err
		}
		path, _ = strconv.Unquote(quoted)
		args = strings.Fields(strings.TrimPrefix(line, quoted))
	} else {
		words := strings.Fields(line)
		if len(words) > 0 {
			path, args = words[0], words[1:]
		}
	}
	if path == "" {
		return nil, errors.New("missing module executable")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(g.Dir, path)
	}
	for i, arg := range args {
		args[i] = strings.ReplaceAll(arg, "*", strconv.Itoa(g.Ctx.Node))
	}
	cmd := exec.CommandContext(ctx, path, append([]string{mode}, args...)...)
	cmd.Dir = g.Dir
	cmd.WaitDelay = time.Second
	cmd.Env = append(os.Environ(),
		"LORD_WORLD="+g.Dir,
		"LORD_PLAYER_FILE="+g.gamedir("player.bin"),
		"LORD_NODE="+strconv.Itoa(g.Ctx.Node),
		"LORD_PLAYER_RECORD=",
		"LORD_OUT_FILE=",
	)
	if (mode == "PLAY" || mode == "RESUME") && g.player != nil {
		cmd.Env = append(cmd.Env, "LORD_PLAYER_RECORD="+strconv.Itoa(g.player.Record),
			"LORD_OUT_FILE="+g.igmOutFile())
	}
	return cmd, nil
}

// ManageIGM implements the sysop's +IGM and -IGM commands.
func (g *Game) ManageIGM(path string, install bool) error {
	command := path
	if strings.ContainsAny(path, " \t\r\n\"") {
		command = strconv.Quote(path)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd, err := g.igmCommand(command, "INSTALL", ctx)
	if err != nil {
		return err
	}
	registry := g.gamedir("3rdparty.lrd")
	g.fmutex(registry)
	defer g.rfmutex(registry)
	lines, places, err := g.igmRegistry()
	if err != nil {
		return err
	}
	for _, p := range places {
		existing, err := g.igmCommand(p.command, "INSTALL", ctx)
		if err == nil && filepath.Clean(existing.Path) == filepath.Clean(cmd.Path) {
			if install {
				return fmt.Errorf("%s is already registered", path)
			}
			return replaceIGMLines(registry, append(lines[:p.line], lines[p.line+2:]...)...)
		}
	}
	if !install {
		return fmt.Errorf("%s is not registered", path)
	}
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("get module description: %w", err)
	}
	description := strings.TrimSpace(string(out))
	if description == "" || strings.ContainsAny(description, "\r\n\x00") {
		return errors.New("INSTALL must print one nonempty menu description")
	}
	for _, p := range places {
		if strings.EqualFold(dispStr(p.description), dispStr(description)) {
			return fmt.Errorf("a module named %q is already registered", description)
		}
	}
	return replaceIGMLines(registry, append(lines, command, description)...)
}

// Replace the registry or resume marker in one operation so another node
// sees either a complete old copy or a complete new copy.
func replaceIGMLines(path string, lines ...string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".igm-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := io.WriteString(tmp, strings.Join(lines, "\r\n")+"\r\n")
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (g *Game) igmOutFile() string {
	return g.gamedir("out" + strconv.Itoa(g.player.Record) + ".lrd")
}

func (g *Game) igmAccess() bool {
	lines, ok := readLines(g.gamedir("igmsec.lrd"))
	if !ok || len(lines) == 0 {
		return true
	}
	minimum, valid := jsParseInt(lines[0])
	if !valid || int64(g.Ctx.Security) >= minimum {
		return true
	}
	g.sln("  These places are restricted by your sysop.")
	for _, line := range lines[min(3, len(lines)):] {
		g.lln(line)
	}
	return false
}

func (g *Game) resumeIGM() {
	if g.Settings.NoIGMsAllowed {
		return
	}
	lines, ok := readLines(g.igmOutFile())
	if !ok || len(lines) < 2 {
		return
	}
	if len(lines) >= 3 && lines[2] != g.player.RealName {
		return
	}
	if lines[1] == "QUIT" {
		fileRemove(g.igmOutFile())
		return
	}
	for _, place := range g.igmPlaces() {
		if place.command == lines[1] && g.igmAccess() {
			g.visitIGM(place, "RESUME")
			return
		}
	}
}

func (g *Game) visitIGM(place igmPlace, mode string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, err := g.igmCommand(place.command, mode, ctx)
	if err != nil {
		g.sln("  Unable to open that place.")
		return
	}
	path := g.igmOutFile()
	if err := replaceIGMLines(path, place.description, place.command, g.player.RealName); err != nil {
		g.fatalf("Unable to save module visit: %v", err)
	}
	g.player.Put()
	g.sln("")
	g.lln("  `%Entering " + place.description)
	err = g.runIGM(ctx, cancel, cmd)
	g.player.ReLoad()
	if errors.Is(err, door.ErrHangup) || errors.Is(err, door.ErrTimeUp) {
		g.exit(0)
	}
	if err != nil {
		g.sln("  The visit was interrupted. You can resume it at your next login.")
		g.moreNomail()
		return
	}
	lines, _ := readLines(path)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		g.fatalf("Unable to clear module visit: %v", err)
	}
	if len(lines) > 1 && lines[1] == "QUIT" {
		g.exit(0)
	}
	g.moreNomail()
}

type igmOutput struct {
	ctx   context.Context
	lines chan []byte
}

func (w *igmOutput) Write(data []byte) (int, error) {
	select {
	case <-w.ctx.Done():
		return 0, w.ctx.Err()
	case w.lines <- append([]byte(nil), data...):
		return len(data), nil
	}
}

func (g *Game) runIGM(ctx context.Context, cancel context.CancelFunc, cmd *exec.Cmd) error {
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer input.Close()
	output := &igmOutput{ctx, make(chan []byte, 8)}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		close(output.lines)
		done <- err
	}()
	g.con.Flush()
	for {
		select {
		case b, ok := <-output.lines:
			if !ok {
				return <-done
			}
			g.con.Print(string(b))
			g.con.Flush()
		default:
			key, ok, err := g.sess.KeyWithin(25 * time.Millisecond)
			if err != nil {
				cancel()
				<-done
				return err
			}
			if ok && key.IsRune() {
				if f, ok := input.(*os.File); ok {
					_ = f.SetWriteDeadline(time.Now().Add(25 * time.Millisecond))
				}
				_, _ = io.WriteString(input, string(key.Rune()))
			}
		}
	}
}

func (g *Game) maintainIGMs() {
	for _, place := range g.igmPlaces() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		cmd, err := g.igmCommand(place.command, "MAINT", ctx)
		if err == nil {
			err = cmd.Run()
		}
		cancel()
		if err != nil && g.con != nil {
			g.sln("  Maintenance failed for " + dispStr(place.description) + ".")
		}
	}
}
