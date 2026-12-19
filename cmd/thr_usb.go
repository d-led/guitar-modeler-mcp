package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/thr/usb"
)

const thrUSBTimeout = 15 * time.Second

func newThrUsbCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "usb",
		Short: "Control a connected THR-II over USB-MIDI",
		Long: "Activate the THR-II's USB-MIDI interface with the symbol table's CRC-32 key, " +
			"upload a .thrl6p patch to the active settings or one of the five user memories, " +
			"and recall a user memory. The amp answers only when its control interface is " +
			"free: quit THR Remote first if it holds the amp over Bluetooth.",
	}
	cmd.AddCommand(newThrUsbStatusCmd(), newThrUsbSelectCmd(), newThrUsbUploadCmd())
	return cmd
}

// withThrUSB opens the amp, activates the protocol and closes it after fn.
func withThrUSB(device string, fn func(context.Context, *usb.Client) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), thrUSBTimeout)
	defer cancel()
	c, err := usb.Open(ctx, device)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	return fn(ctx, c)
}

func newThrUsbStatusCmd() *cobra.Command {
	var device string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Handshake with the THR-II and report firmware and symbol table",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return withThrUSB(device, func(_ context.Context, c *usb.Client) error {
				return printJSON(cmd.OutOrStdout(), c.Status())
			})
		},
	}
	cmd.Flags().StringVar(&device, "device", "", "CoreMIDI endpoint name (default: the USB THR endpoint)")
	return cmd
}

func newThrUsbSelectCmd() *cobra.Command {
	var device string
	cmd := &cobra.Command{
		Use:   "select <1..5>",
		Short: "Recall one of the THR-II's five user memory settings",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			setting, err := strconv.Atoi(args[0])
			if err != nil || setting < 1 || setting > 5 {
				return fmt.Errorf("user setting must be 1..5, got %q", args[0])
			}
			return withThrUSB(device, func(ctx context.Context, c *usb.Client) error {
				if err := c.SelectUserSetting(ctx, setting); err != nil {
					return err
				}
				return printJSON(cmd.OutOrStdout(), map[string]any{
					"selected": setting,
					"status":   c.Status(),
				})
			})
		},
	}
	cmd.Flags().StringVar(&device, "device", "", "CoreMIDI endpoint name (default: the USB THR endpoint)")
	return cmd
}

func newThrUsbUploadCmd() *cobra.Command {
	var device string
	var slot int
	cmd := &cobra.Command{
		Use:   "upload <preset.thrl6p>",
		Short: "Upload a .thrl6p preset to the active settings or a user memory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if slot < 0 || slot > 5 {
				return fmt.Errorf("slot must be 0 (active settings) or 1..5 (user memory), got %d", slot)
			}
			data, err := os.ReadFile(args[0]) // #nosec G304 -- the caller names the preset file
			if err != nil {
				return err
			}
			ep, err := thr.UnmarshalThrl6pEngine(data)
			if err != nil {
				return err
			}
			return withThrUSB(device, func(ctx context.Context, c *usb.Client) error {
				if err := c.UploadPatch(ctx, ep, slot); err != nil {
					return err
				}
				return printJSON(cmd.OutOrStdout(), map[string]any{
					"uploaded": args[0],
					"name":     ep.Name,
					"slot":     slot,
					"status":   c.Status(),
				})
			})
		},
	}
	cmd.Flags().StringVar(&device, "device", "", "CoreMIDI endpoint name (default: the USB THR endpoint)")
	cmd.Flags().IntVar(&slot, "slot", 0, "target slot: 0 = active settings, 1..5 = user memory")
	return cmd
}
