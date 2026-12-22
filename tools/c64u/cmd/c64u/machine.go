package main

import (
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/api"
	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/disasm"
	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/petscii"
	"github.com/spf13/cobra"
)

// machineCmd represents the machine command group
var machineCmd = &cobra.Command{
	Use:   "machine",
	Args:  cobra.NoArgs,
	Short: "Machine control and memory operations",
	Long: `Control the C64 Ultimate machine state and perform memory operations.

Commands include reset, reboot, pause/resume, power control, and direct
memory read/write operations via DMA.

Examples:
  c64u machine reset
  c64u machine reboot`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help() //nolint:errcheck
	},
}

// ============================================================================
// Machine Control Commands
// ============================================================================

var machineResetCmd = &cobra.Command{
	Use:   "reset",
	Args:  cobra.NoArgs,
	Short: "Reset the machine",
	Long:  `Send a reset signal to the machine without changing configuration.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineReset()
		if err != nil {
			formatter.Error("Failed to reset machine", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Machine reset successfully", nil)
	},
}

var machineRebootCmd = &cobra.Command{
	Use:   "reboot",
	Args:  cobra.NoArgs,
	Short: "Reboot the machine",
	Long:  `Restart the machine with cartridge reinitialization.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineReboot()
		if err != nil {
			formatter.Error("Failed to reboot machine", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Machine rebooted successfully", nil)
	},
}

var machinePauseCmd = &cobra.Command{
	Use:   "pause",
	Args:  cobra.NoArgs,
	Short: "Pause the machine",
	Long:  `Pause the machine by pulling the DMA line low.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachinePause()
		if err != nil {
			formatter.Error("Failed to pause machine", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Machine paused", nil)
	},
}

var machineResumeCmd = &cobra.Command{
	Use:   "resume",
	Args:  cobra.NoArgs,
	Short: "Resume the machine",
	Long:  `Resume the machine from paused state.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineResume()
		if err != nil {
			formatter.Error("Failed to resume machine", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Machine resumed", nil)
	},
}

var machinePowerOffCmd = &cobra.Command{
	Use:   "poweroff",
	Args:  cobra.NoArgs,
	Short: "Power off the machine",
	Long: `Power off the machine.

Before switching off, this remembers the device's Wi-Fi MAC address for
'c64u machine poweron' and warns when Wake On Wi-Fi is disabled, since the
machine can then only be switched on again at the machine itself.

Example:
  c64u machine poweroff`,
	Run: func(cmd *cobra.Command, args []string) {
		warnings := rememberWifiMAC()
		resp, err := apiClient.MachinePowerOff()
		if err != nil {
			formatter.Error("Failed to power off machine", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Machine powered off", nil)
		for _, w := range warnings {
			formatter.Warning(w)
		}
	},
}

var machineMenuButtonCmd = &cobra.Command{
	Use:   "menu-button",
	Args:  cobra.NoArgs,
	Short: "Simulate pressing the Menu button",
	Long: `Simulate pressing the Menu button.

On 1541 Ultimate cartridge: Activates the Menu button
On Ultimate 64: Brief press of the Multi Button`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineMenuButton()
		if err != nil {
			formatter.Error("Failed to activate menu button", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success("Menu button activated", nil)
	},
}

// ============================================================================
// Memory Operations
// ============================================================================

var machineWriteMemCmd = &cobra.Command{
	Use:   "write-mem <address> <data>",
	Short: "Write data to memory",
	Long: `Write up to 128 bytes via DMA to specified hex address.

Examples:
  c64u machine write-mem 0400 01020304    # Write hex bytes to screen memory
  c64u machine write-mem d020 00          # Change border color to black`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		addr, err := parseAddress(args[0])
		if err != nil {
			formatter.Error("Invalid address", []string{err.Error()})
			return
		}
		data := args[1]
		if err := checkWriteData(data); err != nil {
			formatter.Error("Invalid data", []string{err.Error()})
			return
		}
		address := fmt.Sprintf("%04X", addr)

		resp, err := apiClient.MachineWriteMem(address, data)
		if err != nil {
			formatter.Error("Failed to write memory", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success(fmt.Sprintf("Wrote data to address $%s", address), nil)
	},
}

var machineWriteMemFileCmd = &cobra.Command{
	Use:   "write-mem-file <address> <file>",
	Short: "Write file contents to memory",
	Long: `Write binary file contents to specified hex address via DMA.

Example:
  c64u machine write-mem-file 0400 screen.bin  # Load screen data`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		address := args[0]
		filePath := args[1]

		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			formatter.Error("File not found", []string{filePath})
			return
		}

		resp, err := apiClient.MachineWriteMemFile(address, filePath)
		if err != nil {
			formatter.Error("Failed to write memory from file", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		fileInfo, _ := os.Stat(filePath)
		data := map[string]interface{}{
			"address": "$" + address,
			"file":    filePath,
			"size":    fileInfo.Size(),
		}
		formatter.Success("Wrote file to memory", data)
	},
}

// checkWriteData accepts bytes as pairs of hex digits. Firmware 1.2.1 writes an
// odd digit count such as "100" as the single byte $10 and still reports
// success, so the device cannot be left to judge.
func checkWriteData(s string) error {
	if s == "" {
		return fmt.Errorf("no bytes given")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return fmt.Errorf("%q is not a sequence of hex byte pairs such as 0102ff", s)
	}
	return nil
}

// parseAddress reads a C64 address written as 0400, $0400 or 0x0400. The device
// accepts nonsense like "zzzz" without complaint and answers with whatever it
// finds, so the check happens here rather than there.
func parseAddress(s string) (int, error) {
	t := strings.TrimSpace(s)
	t = strings.TrimPrefix(t, "$")
	t = strings.TrimPrefix(strings.TrimPrefix(t, "0x"), "0X")
	if t == "" {
		return 0, fmt.Errorf("address is empty")
	}
	v, err := strconv.ParseUint(t, 16, 32)
	if err != nil {
		return 0, fmt.Errorf("%q is not a hexadecimal address", s)
	}
	if v > 0xFFFF {
		return 0, fmt.Errorf("$%X is beyond $FFFF", v)
	}
	return int(v), nil
}

// rangeLength turns an inclusive end address into a byte count: --to 07e7 reads
// up to and including $07E7, because that is how a C64 memory map reads.
func rangeLength(start int, end string) (int, error) {
	last, err := parseAddress(end)
	if err != nil {
		return 0, err
	}
	if last < start {
		return 0, fmt.Errorf("end $%04X is below start $%04X", last, start)
	}
	return last - start + 1, nil
}

var machineReadMemCmd = &cobra.Command{
	Use:   "read-mem <address> [--length N | --to ADDR]",
	Short: "Read memory via DMA",
	Long: `Perform a DMA read and show the memory as a hex dump.

How much to read is either a byte count with --length, or an end address with
--to, which is inclusive: --to 07e7 reads up to and including $07E7. Without
either, 256 bytes are read.

By default the memory is shown as a hex dump. To get the bytes themselves,
add --output (-o) to write them to a file, or --raw to write them to standard
output for piping. Given together they do both, like tee. Either combines with
--length or --to, and all of them hand over the memory exactly as the C64
returned it, with nothing added or removed.

With --raw, standard output carries the memory and nothing else — no
confirmation is printed even when a file was written, so a pipe stays clean.

With --disasm the memory is shown as 6502 assembly instead, one instruction per
line, illegal opcodes marked with *. An instruction that starts inside the range
is shown whole. The disassembler starts at the given address, so start it on an
instruction. DMA sees what the CPU sees: ROM and I/O where they are banked in,
not the RAM underneath.

Addresses may be written as 0400, $0400 or 0x0400.

Examples:
  c64u machine read-mem 0400 --length 1000                    # hex dump
  c64u machine read-mem 0400 --to 07e7                        # screen RAM
  c64u machine read-mem 0400 --to 07e7 --output screen.bin    # binary file
  c64u machine read-mem 0000 --to ffff -o memory.bin          # whole address space
  c64u machine read-mem 0400 --length 1000 --raw | xxd        # pipe the bytes
  c64u machine read-mem 0400 --to 07e7 -o s.bin --raw | xxd    # file and pipe
  c64u machine read-mem e5cd --length 16 --disasm             # KERNAL code
  c64u machine read-mem d020 --length 1`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		outPath, _ := cmd.Flags().GetString("output")
		raw, _ := cmd.Flags().GetBool("raw")

		addr, err := parseAddress(args[0])
		if err != nil {
			formatter.Error("Invalid address", []string{err.Error()})
			return
		}

		length, _ := cmd.Flags().GetInt("length")
		if cmd.Flags().Changed("to") {
			end, _ := cmd.Flags().GetString("to")
			length, err = rangeLength(addr, end)
			if err != nil {
				formatter.Error("Invalid range", []string{err.Error()})
				return
			}
		}

		dis, _ := cmd.Flags().GetBool("disasm")
		readLen := length
		if dis {
			if raw || outPath != "" {
				formatter.Error("Conflicting flags", []string{"--disasm cannot be combined with --raw or --output"})
				return
			}
			if err := disasmRangeError(addr, length); err != nil {
				formatter.Error("Invalid range", []string{err.Error()})
				return
			}
			readLen = disasmReadLength(addr, length)
		}

		address := fmt.Sprintf("%04x", addr)
		resp, err := apiClient.MachineReadMem(address, readLen)
		if err != nil {
			formatter.Error("Failed to read memory", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		if dis {
			printDisasm(addr, resp.RawBody, length)
			return
		}

		// The file is written first, so a failure is reported before any bytes
		// have gone out and half a pipeline has run on them.
		if outPath != "" {
			if err := os.WriteFile(outPath, resp.RawBody, 0o644); err != nil {
				formatter.Error("Failed to write memory to file", []string{err.Error()})
				return
			}
		}

		// With --raw, stdout carries the memory and nothing else — not even a
		// confirmation of the file just written, which would land in the pipe.
		if raw {
			if _, err := os.Stdout.Write(resp.RawBody); err != nil {
				formatter.Error("Failed to write memory to stdout", []string{err.Error()})
			}
			return
		}

		if outPath != "" {
			formatter.Success("Memory written", map[string]interface{}{
				"address": "$" + address,
				"file":    outPath,
				"size":    len(resp.RawBody),
			})
			return
		}

		// Display as hex dump in text mode, raw bytes in JSON mode
		if jsonOut {
			formatter.PrintData(map[string]interface{}{
				"address": "$" + address,
				"length":  len(resp.RawBody),
				"data":    fmt.Sprintf("%x", resp.RawBody),
			})
		} else {
			formatter.PrintHeader(fmt.Sprintf("Memory dump from $%s (%d bytes)", address, len(resp.RawBody)))
			fmt.Println()
			fmt.Print(api.FormatMemoryDump(resp.RawBody, int(addr)))
		}
	},
}

// ============================================================================
// Debug Register (U64 only)
// ============================================================================

var machineHeapCmd = &cobra.Command{
	Use:   "heap",
	Args:  cobra.NoArgs,
	Short: "Show firmware heap statistics",
	Long: `Show the firmware's heap in bytes: free, min_ever_free (the lowest it has been
since boot) and total. A diagnostic for firmware leaks, not for driving the machine.

Sample free before and after a task; a drop that does not come back is a leak.
min_ever_free never recovers, so it shows headroom but cannot tell a leak from a
passing peak. Needs firmware 1.2.1.

Example:
  c64u machine heap`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineHeap()
		if err != nil {
			formatter.Error("Failed to read heap statistics", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.PrintResponse(resp, "Heap statistics")
	},
}

var machineDebugRegCmd = &cobra.Command{
	Use:   "debug-reg",
	Args:  cobra.NoArgs,
	Short: "Read debug register $D7FF (U64 only)",
	Long:  `Read the debug register at $D7FF. This command only works on Ultimate 64 hardware.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineDebugReg()
		if err != nil {
			formatter.Error("Failed to read debug register", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.PrintResponse(resp, "Debug register read")
	},
}

var machineDebugRegSetCmd = &cobra.Command{
	Use:   "debug-reg-set <value>",
	Short: "Write to debug register $D7FF (U64 only)",
	Long: `Write a value to the debug register at $D7FF. This command only works on Ultimate 64 hardware.

Example:
  c64u machine debug-reg-set FF`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		value := args[0]

		resp, err := apiClient.MachineDebugRegSet(value)
		if err != nil {
			formatter.Error("Failed to write debug register", []string{err.Error()})
			return
		}

		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		formatter.Success(fmt.Sprintf("Debug register set to $%s", value), nil)
	},
}

var machineSendKeyCmd = &cobra.Command{
	Use:   "sendkey <string>",
	Short: "Send keystrokes to the C64 keyboard buffer",
	Long: `Convert a string to PETSCII and inject it into the C64 keyboard buffer via DMA.

Escape sequences:
  \n      Return
  \f1-\f8 Function keys F1-F8
  \clr    CLR/HOME
  \del    DEL
  \stop   RUN/STOP
  \home   HOME
  \cup    Cursor up
  \cdn    Cursor down
  \cleft  Cursor left
  \cright Cursor right

Strings longer than 10 characters are sent in chunks with --delay ms between them.

Only programs that read the keyboard buffer see these keystrokes. \stop does not
stop a running BASIC program; 'machine input tap:run_stop' does.

Examples:
  c64u machine sendkey "A"
  c64u machine sendkey 'LOAD"*",8,1\n'
  c64u machine sendkey '\f1'
  c64u machine sendkey 'HELLO\n' --delay 50`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		delay, _ := cmd.Flags().GetInt("delay")
		input := args[0]

		encoded, err := petscii.Encode(input)
		if err != nil {
			formatter.Error("Invalid input", []string{err.Error()})
			return
		}

		if err := apiClient.SendKeyBytes(encoded, time.Duration(delay)*time.Millisecond); err != nil {
			formatter.Error("Failed to send keystrokes", []string{err.Error()})
			return
		}

		formatter.Success(fmt.Sprintf("Sent %d byte(s) to keyboard buffer", len(encoded)), nil)
	},
}

// inputErrorTitle names what went wrong: a missing endpoint, or a batch the
// device refused, such as a full mouse queue (429).
func inputErrorTitle(status int) string {
	if status == http.StatusNotFound || status == http.StatusNotImplemented {
		return "Input is not available on this device"
	}
	return "The device refused the input"
}

// inputUnavailable turns the two ways this endpoint can be missing into an
// answer that says which one it is, since both look like a plain failure.
func inputUnavailable(resp *api.Response) []string {
	switch resp.StatusCode {
	case http.StatusNotFound:
		return []string{
			"This firmware has no input endpoint - it arrived with firmware 1.2.0 on the Commodore 64 Ultimate",
			"and with 3.15 on the other Ultimate products.",
			"Check the installed version with 'c64u info' and update the Ultimate to use this command.",
		}
	case http.StatusNotImplemented:
		return []string{
			"This product has no Ultimate 64 input hardware.",
			"The endpoint exists, but only the Ultimate 64 family can inject key and joystick input;",
			"on a cartridge in a real C64 the keyboard belongs to the C64. Use 'machine sendkey' instead,",
			"which reaches programs that read the KERNAL keyboard buffer.",
		}
	}
	return resp.Errors
}

var machineInputCmd = &cobra.Command{
	Use:   "input [event...]",
	Short: "Press, release or tap keys, joystick directions and mouse buttons",
	Long: `Inject keyboard, joystick and mouse input at the hardware level.

Unlike 'sendkey', which fills the KERNAL keyboard buffer, this drives the key
matrix and the joystick ports, so programs that scan the hardware themselves -
games, the firmware menu, the machine code monitor - see the input too.

Each argument is one event, and one call is one batch that the Ultimate applies
atomically: if any event is invalid, nothing is applied. For the same reason a key
held around another event needs calls of its own - pressed and released in the
same batch, shift is let go with the tap and the C64 never sees it.

  press:<inputs>     hold until released
  release:<inputs>   let go
  tap:<inputs>       press and release
  release-all        clear every injected input
  joyN:<inputs>      after a transition, addresses joystick port 1 or 2
  mouse:<buttons>    after a transition, addresses the mouse
  move:X,Y           moves the mouse; positive is right and down
  wheel:V[,H]        turns the vertical (and horizontal) wheel by detents

Inputs are joined with '+'. A keyboard event takes up to 8 of: letters a-z,
digits 0-9, f1, f3, f5, f7, left_shift, right_shift, ctrl, commodore, run_stop,
restore, return, space, inst_del, clr_home, cursor_up_down, cursor_left_right,
plus, minus, star, slash, equals, comma, period, colon, semicolon, at, pound,
arrow_up, arrow_left. A joystick event takes up to 7 of: up, down, left, right,
fire, fire2, fire3. restore has to stand alone and can only be tapped.

The mouse is a 1351 on control port 1. A mouse event takes up to 3 buttons of:
left, right, middle. A move within -127..127 on both axes is one report;
larger ones, up to 32512 per axis, are sent as a path of up to 256 steps 20 ms
apart. The wheel turns -64..64 detents per axis. The device queues up to 1024
mouse reports and refuses a batch that does not fit, naming the room left.
release-all, a reset and a reboot detach the mouse.

A batch holds 1 to 64 events and must serialise to under 4096 bytes and at most
1024 JSON values, which is about 330 mouse path steps.

The state that results is printed afterwards, as with --show.

Requires the Ultimate 64 input hardware: a Commodore 64 Ultimate on firmware
1.2.0 or newer, or an Ultimate 64 on 3.15 or newer. Mouse events need firmware 1.2.1
on the Commodore 64 Ultimate.

Examples:
  c64u machine input --show
  c64u machine input tap:commodore+o
  c64u machine input press:joy2:up+fire
  c64u machine input move:300,-40 tap:mouse:left
  c64u machine input press:left_shift
  c64u machine input tap:mouse:left
  c64u machine input release:left_shift
  c64u machine input release-all`,
	Run: func(cmd *cobra.Command, args []string) {
		show, _ := cmd.Flags().GetBool("show")

		if show || len(args) == 0 {
			resp, err := apiClient.MachineInputState()
			if err != nil {
				formatter.Error("Failed to read input state", []string{err.Error()})
				return
			}
			if resp.HasErrors() {
				formatter.Error(inputErrorTitle(resp.StatusCode), inputUnavailable(resp))
				return
			}
			formatter.PrintData(resp.Data)
			return
		}

		events := make([]api.InputEvent, 0, len(args))
		for _, arg := range args {
			event, err := api.ParseInputEvent(arg)
			if err != nil {
				formatter.Error("Invalid event", []string{err.Error()})
				return
			}
			events = append(events, event)
		}

		resp, err := apiClient.MachineInput(events)
		if err != nil {
			formatter.Error("Invalid batch", []string{err.Error()})
			return
		}
		if resp.HasErrors() {
			formatter.Error(inputErrorTitle(resp.StatusCode), inputUnavailable(resp))
			return
		}

		formatter.Success(fmt.Sprintf("Applied %d event(s)", len(events)), resp.Data)
	},
}

var machineMenuScreenCmd = &cobra.Command{
	Use:   "menu-screen",
	Args:  cobra.NoArgs,
	Short: "Show the active firmware menu screen",
	Long: `Read the Ultimate's own menu screen as text.

The device returns a 40x25 character matrix followed by a 40x25 colour matrix,
so the menu can be inspected without the video stream. Open the menu first with
'machine menu-button'; with no menu on screen the device answers 404.

Requires firmware 1.2.0 or newer on the Commodore 64 Ultimate, 3.15 or newer on
the other Ultimate products.`,
	Run: func(cmd *cobra.Command, args []string) {
		resp, err := apiClient.MachineMenuScreen()
		if err != nil {
			formatter.Error("Failed to read the menu screen", []string{err.Error()})
			return
		}
		if resp.StatusCode == http.StatusNotFound {
			formatter.Error("No menu screen is active", []string{
				"Open the Ultimate menu first: c64u machine menu-button",
				"On firmware older than 1.2.0 (C64 Ultimate) or 3.15 (other Ultimates) this endpoint does not exist at all.",
			})
			return
		}
		if resp.HasErrors() {
			formatter.Error("API returned errors", resp.Errors)
			return
		}

		screen, err := api.DecodeMenuScreen(resp.RawBody)
		if err != nil {
			formatter.Error("Unexpected menu screen", []string{err.Error()})
			return
		}

		for _, row := range screen.Rows {
			fmt.Println(row)
		}
	},
}

func init() {
	// Add control commands
	machineCmd.AddCommand(machineResetCmd)
	machineCmd.AddCommand(machineRebootCmd)
	machineCmd.AddCommand(machinePauseCmd)
	machineCmd.AddCommand(machineResumeCmd)
	machineCmd.AddCommand(machinePowerOffCmd)
	machineCmd.AddCommand(machineMenuButtonCmd)
	machineCmd.AddCommand(machineSendKeyCmd)
	machineCmd.AddCommand(machineInputCmd)
	machineInputCmd.Flags().Bool("show", false, "Show the inputs the REST API currently holds")
	machineCmd.AddCommand(machineMenuScreenCmd)
	machineSendKeyCmd.Flags().Int("delay", 100, "Delay between chunks in milliseconds")

	// Add memory operation commands
	machineCmd.AddCommand(machineWriteMemCmd)
	machineCmd.AddCommand(machineWriteMemFileCmd)
	machineCmd.AddCommand(machineReadMemCmd)

	// Add debug register commands
	machineCmd.AddCommand(machineHeapCmd)
	machineCmd.AddCommand(machineDebugRegCmd)
	machineCmd.AddCommand(machineDebugRegSetCmd)

	// Add flags
	machineReadMemCmd.Flags().Int("length", 256, "Number of bytes to read")
	machineReadMemCmd.Flags().String("to", "", "Read up to and including this address, instead of --length")
	machineReadMemCmd.Flags().StringP("output", "o", "", "Write the raw bytes to this file instead of a hex dump")
	machineReadMemCmd.Flags().Bool("raw", false, "Write the raw bytes to stdout instead of a hex dump, for piping")
	machineReadMemCmd.Flags().Bool("disasm", false, "Show the memory as 6502 assembly instead of a hex dump")
	machineReadMemCmd.MarkFlagsMutuallyExclusive("length", "to")
}

// disasmRangeError rejects a range --disasm cannot show: an empty one, or one
// running past $FFFF, where the printed addresses would wrap.
func disasmRangeError(addr, length int) error {
	if length < 1 {
		return fmt.Errorf("--disasm needs a length of at least 1, got %d", length)
	}
	if addr+length > 0x10000 {
		return fmt.Errorf("$%04X + %d bytes runs past $FFFF", addr, length)
	}
	return nil
}

// disasmReadLength reads up to two bytes past the range, the most an
// instruction starting in it can need, but never past $FFFF.
func disasmReadLength(addr, length int) int {
	return min(length+2, max(length, 0x10000-addr))
}

// printDisasm shows the instructions that start within the first length bytes.
func printDisasm(addr int, mem []byte, length int) {
	results := disasm.DisassembleRange(uint16(addr), mem, length)
	if jsonOut {
		rows := make([]map[string]interface{}, len(results))
		for i, r := range results {
			hex := make([]string, len(r.Bytes))
			for j, b := range r.Bytes {
				hex[j] = fmt.Sprintf("%02X", b)
			}
			rows[i] = map[string]interface{}{
				"address":  fmt.Sprintf("$%04X", r.Address),
				"bytes":    strings.Join(hex, " "),
				"mnemonic": r.Mnemonic,
				"operand":  r.Operand,
				"comment":  r.Comment,
				"illegal":  r.Illegal,
			}
		}
		formatter.PrintData(map[string]interface{}{
			"address":      fmt.Sprintf("$%04X", addr),
			"instructions": rows,
		})
		return
	}
	formatter.PrintHeader(fmt.Sprintf("Disassembly from $%04X (%d bytes)", addr, length))
	fmt.Println()
	for _, r := range results {
		fmt.Println(strings.TrimRight(r.String(), " "))
	}
}
