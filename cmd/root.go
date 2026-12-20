package cmd

import (
	"fmt"
	"net/http"
	"os"
	"runtime/debug"

	"github.com/sebag90/paguro/internal/container"
	"github.com/spf13/cobra"
)

// imageFlag is shared by every command that can create a container.
var imageFlag string

// sandboxFlag starts containers without bind-mounting the working directory.
var sandboxFlag bool

// deviceFlag lists host devices (paths or CDI names) for new containers.
var deviceFlag []string

// volumeFlag lists host:container bind mounts for new containers.
var volumeFlag []string

// version is the paguro release. Release builds set it via
// -ldflags "-X github.com/sebag90/paguro/cmd.version=v0.1.0"; it must stay a
// constant string for the linker to be able to overwrite it. When it is left
// at "dev", the module version recorded in the build info is used instead
// (set by "go install ...@version" and by plain "go build" with VCS stamping).
var version = "dev"

func resolvedVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return version
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "paguro",
	Short: "Per-directory development containers on top of Podman",
	Long: `paguro manages one container per working directory.

The container's name is derived from the current directory, and its main
process is an idle keep-alive, so it stays up after you leave a shell. Run
"paguro shell" to open a new session at any time.`,
	Version:       resolvedVersion(),
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "paguro: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&imageFlag, "image", container.DefaultImage,
		"image used when creating a new project container")
	rootCmd.PersistentFlags().BoolVarP(&sandboxFlag, "sandbox", "s", false,
		"start the container without bind-mounting the current directory")
	rootCmd.PersistentFlags().StringArrayVar(&deviceFlag, "device", nil,
		"host device for a new container, a path or CDI name (e.g. /dev/dri, nvidia.com/gpu=all); repeatable")
	rootCmd.PersistentFlags().StringArrayVar(&volumeFlag, "volume", nil,
		"bind mount for a new container, host:container[:ro]; repeatable")
}

// connect opens the daemon connection and negotiates the API version, so that
// an older Docker daemon is not asked for an API version newer than it speaks.
// The socket path is returned for the callers that need it for hijacked
// sessions.
func connect() (*http.Client, string, error) {
	socket := container.SocketPath()
	client := container.NewClient(socket)
	if err := container.NegotiateApiVersion(client); err != nil {
		return nil, "", err
	}
	return client, socket, nil
}
