package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cylixlee/fwb/internal/consts"
	"github.com/cylixlee/fwb/internal/handler"
	"github.com/cylixlee/fwb/internal/srv"
)

func (c *Struct) doctorCommand() *cobra.Command {
	return &cobra.Command{
		Use:   consts.CommandDoctor,
		Short: handler.Translate(consts.KeyCommandDoctor),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			report := c.diagnostics.Collect(cmd.Context())
			for _, entry := range report.Entries {
				fmt.Printf(consts.FormatDoctorLine, statusToken(entry.Level), strings.TrimSpace(handler.Translate(entry.Code, entry.Args...)))
			}
			return nil
		},
	}
}

func (c *Struct) cleanCommand() *cobra.Command {
	clean := &cobra.Command{
		Use:   consts.CommandClean,
		Short: handler.Translate(consts.KeyCommandClean),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			withSDK, _ := cmd.Flags().GetBool(consts.FlagSDK)
			all, _ := cmd.Flags().GetBool(consts.FlagAll)
			report, err := c.cleaner.Clean(cmd.Context(), srv.CleanOptions{All: all, WithSDK: withSDK})
			if err != nil {
				return err
			}
			for _, path := range report.Mirrors {
				fmt.Println(handler.Translate(consts.KeyCleanMirror, path))
			}
			if report.SDK != "" {
				fmt.Println(handler.Translate(consts.KeyCleanSDK, report.SDK))
			}
			return nil
		},
	}
	clean.Flags().Bool(consts.FlagSDK, false, handler.Translate(consts.KeyCleanFlagSDK))
	clean.Flags().Bool(consts.FlagAll, false, handler.Translate(consts.KeyCleanFlagAll))
	return clean
}

func (c *Struct) versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   consts.CommandVersion,
		Short: handler.Translate(consts.KeyCommandVersion),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return c.printVersion()
		},
	}
}

func (c *Struct) helpCommand() *cobra.Command {
	return &cobra.Command{
		Use:   consts.CommandHelp + " [command]",
		Short: handler.Translate(consts.KeyCommandHelp),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, _, err := cmd.Root().Find(args)
			if err != nil {
				return errors.New(handler.Translate(consts.KeyUnknownCommand, args[0]))
			}
			return target.Help()
		},
	}
}

func (c *Struct) listCommand() *cobra.Command {
	return &cobra.Command{
		Use:     consts.CommandList,
		Aliases: []string{consts.CommandTree},
		Short:   handler.Translate(consts.KeyCommandList),
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			inventory, err := c.inventory.Collect(cmd.Context())
			if err != nil {
				return err
			}
			printInventory(inventory)
			return nil
		},
	}
}
