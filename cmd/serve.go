package cmd

import (
	"log"

	"github.com/spf13/cobra"

	"pi-zero-cec/cec"
	"pi-zero-cec/server"
)

var servePort int

var config = &cec.Config{
	Port:                 8080,
	CecDevice:            "/dev/cec0",
	TargetLogicalAddress: 0,
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Run the UDP-CEC bridge server (foreground)",
	RunE: func(cmd *cobra.Command, args []string) error {

		conn, err := server.Listen(config.Port)
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()

		log.Printf("[udp] listening on %d", config.Port)

		errCh := make(chan error, 1)
		go func() {
			errCh <- server.Serve(conn, config)
		}()

		return <-errCh
	},
}

func init() {
	serveCmd.Flags().IntVar(&config.Port, "port", 9250, "UDP port to listen on")
	rootCmd.AddCommand(serveCmd)
}
