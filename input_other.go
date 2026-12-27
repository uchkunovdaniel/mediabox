//go:build !linux && !windows

package main

import "errors"

func openInput() (input, error) { return nil, errors.New("only on Linux and Windows") }
