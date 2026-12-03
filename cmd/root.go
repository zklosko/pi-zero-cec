/*
Copyright © 2026 Zachary Klosko <zklosko@hopecentral.com>
*/
package cmd

import (
	"fmt"
	"log"
	"os"
	"pi-zero-cec/cec"
	"pi-zero-cec/server"

	"github.com/spf13/cobra"
)

var config = &cec.Config{
	Port:                 8080,
	CecDevice:            "/dev/cec0",
	TargetLogicalAddress: 0,
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pi-zero-cec",
	Short: "UDP to CEC translator utility",
	Long: `Pi Zero CEC translates UDP packets to CEC commands,
	sent to a local display. Developed for Linux/Raspberry Pi,
	expecting cec-ctl (part of the v4l-tuils package).`,

	RunE: func(cmd *cobra.Command, args []string) error {
		conn, err := server.Listen(config.Port)
		if err != nil {
			return err
		}
		defer conn.Close()

		log.Printf("[udp] listening on %d", config.Port)
		return server.Serve(conn, config)
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&config.CecDevice, "device", "/dev/cec0", "CEC device path")
	rootCmd.PersistentFlags().IntVar(&config.TargetLogicalAddress, "to", 0, "Target logical address (0-15)")
	rootCmd.PersistentFlags().StringVar(&config.CecAdapterType, "adapter-type", "", "Adapter type for cec-ctl (e.g. tv, playback, audio, switch)")

	rootCmd.PersistentFlags().IntVar(&config.Port, "port", 9250, "UDP port to listen on")
}
