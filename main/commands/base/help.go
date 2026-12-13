// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package base

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Help implements the 'help' command.
func Help(w io.Writer, args []string) {
	cmd := RootCommand
Args:
	for i, arg := range args {
		for _, sub := range cmd.Commands {
			if sub.Name() == arg {
				cmd = sub
				continue Args
			}
		}

		// helpSuccess is the help command using as many args as possible that would succeed.
		helpSuccess := CommandEnv.Exec + " help"
		if i > 0 {
			helpSuccess += " " + strings.Join(args[:i], " ")
		}
		fmt.Fprintf(os.Stderr, "%s help %s: unknown help topic. Run '%s'.\n", CommandEnv.Exec, strings.Join(args, " "), helpSuccess)
		SetExitStatus(2) // failed at 'xray help cmd'
		Exit()
	}

	if len(cmd.Commands) > 0 {
		PrintUsage(os.Stdout, cmd)
	} else {
		buildCommandText(cmd)
		if cmd.Runnable() {
			fmt.Fprintf(os.Stdout, "usage: %s\n\n", cmd.UsageLine)
		}
		fmt.Fprintln(os.Stdout, strings.TrimSpace(cmd.Long))
	}
}

// text/template is avoided on purpose: it stops the linker from dropping unused methods,
// which makes the binary noticeably bigger.

// PrintUsage prints usage of cmd to w
func PrintUsage(w io.Writer, cmd *Command) {
	buildCommandText(cmd)
	// Minimum width of the command column
	width := 12
	for _, c := range cmd.Commands {
		width = max(width, len(c.Name()))
	}
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	fmt.Fprintf(bw, "%s\n\nUsage:\n\n\t%s <command> [arguments]\n\nThe commands are:\n\n", strings.TrimSpace(cmd.Long), cmd.UsageLine)
	for _, c := range cmd.Commands {
		if c.Short != "" && (c.Runnable() || len(c.Commands) > 0) {
			fmt.Fprintf(bw, "\t%-*s %s\n", width, c.Name(), c.Short)
		}
	}
	name := cmd.LongName()
	if name != "" {
		name = " " + name
	}
	fmt.Fprintf(bw, "\nUse \"%s help%s <command>\" for more information about a command.\n", CommandEnv.Exec, name)
}

// buildCommandText fills in the executable name
func buildCommandText(cmd *Command) {
	r := strings.NewReplacer("{{.Exec}}", CommandEnv.Exec, "{{.LongName}}", cmd.LongName())
	cmd.UsageLine = r.Replace(cmd.UsageLine)
	cmd.Long = r.Replace(cmd.Long)
}
