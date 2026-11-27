package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/domain"
	"github.com/cylixlee/fwb/internal/handler"
)

func (c *Struct) pingCommand() *cobra.Command {
	return &cobra.Command{
		Use:    consts.CommandPing + " <target>",
		Short:  handler.Translate(consts.KeyCommandPing),
		Hidden: true,
		Args:   argsExactly(1, consts.KeyUsagePing),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			return c.hooks.Ping(cmd.Context(), target)
		},
	}
}

func (c *Struct) installCommand() *cobra.Command {
	return &cobra.Command{
		Use:    consts.CommandInstall + " <target> <localPath> <appName>",
		Short:  handler.Translate(consts.KeyCommandInstall),
		Hidden: true,
		Args:   argsExactly(3, consts.KeyUsageInstall),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			return c.hooks.Install(cmd.Context(), target, args[1])
		},
	}
}

func (c *Struct) uninstallCommand() *cobra.Command {
	return &cobra.Command{
		Use:    consts.CommandUninstall + " <target> <appName>",
		Short:  handler.Translate(consts.KeyCommandUninstall),
		Hidden: true,
		Args:   argsExactly(2, consts.KeyUsageUninstall),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			return c.hooks.Uninstall(cmd.Context(), target)
		},
	}
}

func (c *Struct) launchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:    consts.CommandLaunch + " <target> <appName> [engineOptions]",
		Short:  handler.Translate(consts.KeyCommandLaunch),
		Hidden: true,
		Args:   argsAtLeast(2, consts.KeyUsageLaunch),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			options := strings.Join(args[2:], consts.ArgumentSeparator)
			return c.launcher.Launch(cmd.Context(), target, options, os.Stdout, c.reporter)
		},
	}
	// Flutter expands ${engineOptions} into separate argv entries that start
	// with "--"; stop flag parsing after the app name.
	cmd.Flags().SetInterspersed(false)
	return cmd
}

func (c *Struct) buildCommand() *cobra.Command {
	return &cobra.Command{
		Use:    consts.CommandBuild + " <target>",
		Short:  handler.Translate(consts.KeyCommandBuild),
		Hidden: true,
		Args:   argsExactly(1, consts.KeyUsageBuild),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			artifact, err := c.launcher.Build(cmd.Context(), target, os.Stdout, c.reporter)
			if err != nil {
				return err
			}
			fmt.Println(handler.Translate(consts.KeyBuildDone, artifact.Path))
			return nil
		},
	}
}

// deviceNamings maps the registered custom devices to their localized names.

func deviceNamings() []domain.DeviceNaming {
	return []domain.DeviceNaming{
		{
			Target:  consts.TargetWindows,
			Label:   handler.Translate(consts.KeyDeviceWindowsLabel),
			SDKName: handler.Translate(consts.KeyDeviceWindowsSDKName),
		},
		{
			Target:  consts.TargetAndroid,
			Label:   handler.Translate(consts.KeyDeviceAndroidLabel),
			SDKName: handler.Translate(consts.KeyDeviceAndroidSDKName),
		},
	}
}

func (c *Struct) installDeviceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   consts.CommandInstallDevice,
		Short: handler.Translate(consts.KeyCommandInstallDevice),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := c.hooks.Register(cmd.Context(), deviceNamings())
			if err != nil {
				return err
			}
			for _, target := range reg.Written {
				fmt.Println(handler.Translate(consts.KeyDeviceInstalled, string(target), reg.Path))
			}
			for _, id := range reg.Pruned {
				fmt.Println(handler.Translate(consts.KeyDevicePruned, id))
			}
			if !reg.Enabled {
				fmt.Println(handler.Translate(consts.KeyDeviceHintEnable))
			}
			fmt.Println(handler.Translate(consts.KeyDeviceHintNext))
			return nil
		},
	}
}

func (c *Struct) uninstallDeviceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   consts.CommandUninstallDevice,
		Short: handler.Translate(consts.KeyCommandUninstallDevice),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, removed, err := c.hooks.Unregister()
			if err != nil {
				return err
			}
			for _, target := range removed {
				fmt.Println(handler.Translate(consts.KeyDeviceRemoved, string(target), path))
			}
			return nil
		},
	}
}

func (c *Struct) forwardCommand() *cobra.Command {
	return &cobra.Command{
		Use:    consts.CommandForward + " <target> <devicePort> <hostPort>",
		Short:  handler.Translate(consts.KeyCommandForward),
		Hidden: true,
		Args:   argsExactly(3, consts.KeyUsageForward),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := parseTarget(args[0])
			if err != nil {
				return err
			}
			devicePort, err := parsePort(args[1])
			if err != nil {
				return err
			}
			hostPort, err := parsePort(args[2])
			if err != nil {
				return err
			}
			return c.hooks.Forward(cmd.Context(), target, devicePort, hostPort)
		},
	}
}
