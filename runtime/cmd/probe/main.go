package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	kit "unbound.local/runtime"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: probe python|quickjs|tcc|esbuild (trusted installed tools only)")
		os.Exit(2)
	}
	result, err := kit.Probe(context.Background(), os.Args[1])
	if errors.Is(err, kit.ErrMissing) {
		fmt.Println("NOT FOUND:", os.Args[1])
		os.Exit(3)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("PASS:", os.Args[1])
	fmt.Println(result)
}
