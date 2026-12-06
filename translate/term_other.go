//go:build !unix

package main

func termColumns(fd int) int { return 0 }
