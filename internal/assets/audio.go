package assets

import "embed"

//go:embed audio/*.ogg audio/*.s16le
var cueFiles embed.FS

// Cue returns a built-in gameplay sound in both supported encodings.
func Cue(name string) (opus, pcm []byte) {
	opus, _ = cueFiles.ReadFile("audio/" + name + ".ogg")
	pcm, _ = cueFiles.ReadFile("audio/" + name + ".s16le")
	return opus, pcm
}
