package utils

import (
	"os/exec"
)

// ExecLookUp checks if a binary/executable is present in our
// PATH specifcations or directories
func ExecLookUp(e string) bool {
	_, err := exec.LookPath(e)
	if err != nil {
		return false
	}
	return true
}
