package cli

import (
	"errors"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/handler"
)

func argsExactly(n int, usageKey string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return errors.New(handler.Translate(usageKey))
		}
		return nil
	}
}

func argsAtLeast(n int, usageKey string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n {
			return errors.New(handler.Translate(usageKey))
		}
		return nil
	}
}

// parseTarget reads the target argument of a custom-device hook.
func parseTarget(value string) (consts.Target, error) {
	target := consts.Target(value)
	if !target.Supported() {
		return "", domain.NewError(consts.ErrorCodeTargetUnsupported, value)
	}
	return target, nil
}

// parsePort reads a port argument of the forward hook.
func parsePort(value string) (int, error) {
	port, err := strconv.Atoi(value)
	if err != nil || port <= 0 || port > 65535 {
		return 0, errors.New(handler.Translate(consts.KeyUsageForward))
	}
	return port, nil
}
