// Package marlin implements a G-code driver for Marlin-based 3D printers.
// This replaces the mjolnir driver to output PLA blobs instead of hammer strikes.
package marlin

import (
	"bufio"
	"fmt"
	"image"
	"io"
	"strings"
)

// UnitsPerMM matches SeedHammer's internal coordinate system
const UnitsPerMM = 20.0

// Driver controls a Marlin-based 3D printer over USB serial
type Driver struct {
	serial       io.ReadWriter
	reader       *bufio.Reader
	speed        int     // move speed mm/min
	blobSize     float64 // mm extrusion per blob
	extrudeSpeed int     // extrusion speed mm/min
	zHeight      float64 // nozzle height for blobs
	nozzleTemp   int     // PLA ~200°C
}

// Config holds printer configuration parameters
type Config struct {
	Speed        int     // move speed mm/min (default 3000)
	BlobSize     float64 // mm extrusion per blob (default 0.3)
	ExtrudeSpeed int     // extrusion speed mm/min (default 300)
	ZHeight      float64 // nozzle height mm (default 0.15)
	NozzleTemp   int     // nozzle temperature °C (default 200)
}

// DefaultConfig returns sensible starting parameters
func DefaultConfig() Config {
	return Config{
		Speed:        3000,
		BlobSize:     0.3,
		ExtrudeSpeed: 300,
		ZHeight:      0.15,
		NozzleTemp:   200,
	}
}

// New creates a new Marlin driver
func New(serial io.ReadWriter, cfg Config) *Driver {
	return &Driver{
		serial:       serial,
		reader:       bufio.NewReader(serial),
		speed:        cfg.Speed,
		blobSize:     cfg.BlobSize,
		extrudeSpeed: cfg.ExtrudeSpeed,
		zHeight:      cfg.ZHeight,
		nozzleTemp:   cfg.NozzleTemp,
	}
}

// Init prepares the printer for blob printing
func (d *Driver) Init() error {
	cmds := []string{
		"G28 X Y",                                    // Home XY only
		"G92 E0",                                     // Zero extruder position
		fmt.Sprintf("G0 Z%.2f F500", d.zHeight),     // Set Z height
		fmt.Sprintf("M104 S%d", d.nozzleTemp),       // Start heating nozzle
		fmt.Sprintf("M109 S%d", d.nozzleTemp),       // Wait for nozzle temp
		"G92 E0",                                     // Zero extruder again
	}
	for _, cmd := range cmds {
		if err := d.send(cmd); err != nil {
			return fmt.Errorf("init failed at %q: %w", cmd, err)
		}
	}
	return nil
}

// End finishes printing and cools down
func (d *Driver) End() error {
	cmds := []string{
		"G0 X0 Y0 F3000", // Return to home
		"M104 S0",        // Heater off
		"M84",            // Motors off
	}
	for _, cmd := range cmds {
		if err := d.send(cmd); err != nil {
			return fmt.Errorf("end failed at %q: %w", cmd, err)
		}
	}
	return nil
}

// Command represents a single engrave command from SeedHammer
type Command struct {
	Line  bool        // true = blob (was: strike), false = move only
	Coord image.Point // position in SeedHammer units
}

// Execute runs a single command
func (d *Driver) Execute(cmd Command) error {
	// Convert SeedHammer units to mm
	x := float64(cmd.Coord.X) / UnitsPerMM
	y := float64(cmd.Coord.Y) / UnitsPerMM

	// Move to position
	moveCmd := fmt.Sprintf("G0 X%.3f Y%.3f F%d", x, y, d.speed)
	if err := d.send(moveCmd); err != nil {
		return fmt.Errorf("move failed: %w", err)
	}

	// Extrude blob if this is a Line (mark) command
	if cmd.Line {
		// Small retract after blob helps with stringing
		blobCmd := fmt.Sprintf("G1 E%.4f F%d", d.blobSize, d.extrudeSpeed)
		if err := d.send(blobCmd); err != nil {
			return fmt.Errorf("blob failed: %w", err)
		}
	}

	return nil
}

// ExecutePlan runs a full engrave plan
func (d *Driver) ExecutePlan(commands <-chan Command) error {
	if err := d.Init(); err != nil {
		return err
	}

	var extruderPos float64
	for cmd := range commands {
		// Convert SeedHammer units to mm
		x := float64(cmd.Coord.X) / UnitsPerMM
		y := float64(cmd.Coord.Y) / UnitsPerMM

		// Move to position
		moveCmd := fmt.Sprintf("G0 X%.3f Y%.3f F%d", x, y, d.speed)
		if err := d.send(moveCmd); err != nil {
			return fmt.Errorf("move failed: %w", err)
		}

		// Extrude blob if this is a Line (mark) command
		if cmd.Line {
			extruderPos += d.blobSize
			blobCmd := fmt.Sprintf("G1 E%.4f F%d", extruderPos, d.extrudeSpeed)
			if err := d.send(blobCmd); err != nil {
				return fmt.Errorf("blob failed: %w", err)
			}
		}
	}

	return d.End()
}

// send writes a G-code command and waits for acknowledgment
func (d *Driver) send(gcode string) error {
	_, err := fmt.Fprintf(d.serial, "%s\n", gcode)
	if err != nil {
		return fmt.Errorf("write failed: %w", err)
	}
	return d.waitOK()
}

// waitOK reads responses until "ok" is received
func (d *Driver) waitOK() error {
	for {
		line, err := d.reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read failed: %w", err)
		}
		line = strings.TrimSpace(line)

		// Success
		if strings.HasPrefix(line, "ok") {
			return nil
		}

		// Error from printer
		if strings.HasPrefix(line, "error") || strings.HasPrefix(line, "Error") {
			return fmt.Errorf("printer error: %s", line)
		}

		// Ignore other output (temperature reports, etc)
	}
}

// SetSpeed changes move speed (mm/min)
func (d *Driver) SetSpeed(speed int) {
	d.speed = speed
}

// SetBlobSize changes extrusion amount per blob (mm)
func (d *Driver) SetBlobSize(size float64) {
	d.blobSize = size
}
