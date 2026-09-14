package cec

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type CecResult struct {
	Command string
	Ok      bool
	Code    int
	Stdout  string
	Stderr  string
	Args    []string
}

func cecCtlBin() string {
	if bin := os.Getenv("CEC_CTL_BIN"); bin != "" {
		return bin
	}
	return "cec-ctl"
}

func runCecBin(args []string) (CecResult, error) {
	cmd := exec.Command(cecCtlBin(), args...)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	runErr := cmd.Run()

	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) {
		return CecResult{}, runErr
	}

	code := 0
	if exitErr != nil {
		code = exitErr.ExitCode()
	}

	return CecResult{
		Ok:     runErr == nil,
		Code:   code,
		Stdout: stdoutBuf.String(),
		Stderr: stderrBuf.String(),
		Args:   args,
	}, nil
}

func knownCommandNames() string {
	names := make([]string, 0, len(COMMANDS))
	for name := range COMMANDS {
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

func claimAdapter(config *Config) (CecResult, error) {
	flag := "--" + config.CecAdapterType
	return runCecBin([]string{"-d", config.CecDevice, flag})
}

func Send(rawCommand string, config *Config) CecResult {
	if claimResult, err := claimAdapter(config); err != nil || !claimResult.Ok {
		msg := "unknown error"
		if err != nil {
			msg = err.Error()
		} else {
			msg = strings.TrimSpace(claimResult.Stderr)
		}
		fmt.Printf("[cec] warning: could not claim adapter as %s on %s: %s\n", config.CecAdapterType, config.CecDevice, msg)
		fmt.Println("[cec] if commmands run but the display doesn't respond, check the display's CEC settings.")
	}

	command := strings.TrimSpace(rawCommand)

	if command == "" {
		return CecResult{
			Command: command,
			Ok:      false,
			Stderr:  fmt.Sprintf("No command received. Known commands %s, or RAW:<args>", knownCommandNames()),
		}
	}

	if strings.HasPrefix(strings.ToUpper(command), "RAW:") {
		argsStr := strings.TrimSpace(command[4:])
		var extraArgs []string
		if argsStr != "" {
			extraArgs = strings.Fields(argsStr)
		}
		fullArgs := append([]string{"-d", config.CecDevice}, extraArgs...)

		result, err := runCecBin(fullArgs)
		if err != nil {
			return CecResult{
				Command: command,
				Ok:      false,
				Stderr:  err.Error(),
				Args:    fullArgs,
			}
		}
		result.Command = command
		return result
	}

	builder, ok := COMMANDS[strings.ToUpper(command)]
	if !ok {
		return CecResult{
			Command: command,
			Ok:      false,
			Stderr:  fmt.Sprintf("Unknown command %q. Known commands %s, or RAW:<args>", command, knownCommandNames()),
		}
	}

	args := builder(config)
	result, err := runCecBin(args)

	if err != nil {
		return CecResult{
			Command: command,
			Ok:      false,
			Stderr:  err.Error(),
			Args:    args,
		}
	}
	result.Command = command
	return result
}
