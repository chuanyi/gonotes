//go:build !windows || (!amd64 && !arm64)

package winstartup

func Prepare() error { return nil }
