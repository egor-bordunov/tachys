// tachys.mod: Einstellungen für ein Projekt. Gesucht wird neben der ersten
// Datei und in den Ordnern darüber.
package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type config struct {
	path               string
	gcOff, checksOff   bool
	gcInitial, gcMax   uint64
	gcThreads, threads int
}

func parseSize(s string) (uint64, bool) {
	units := []struct {
		name string
		n    uint64
	}{{"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}, {"B", 1}}
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	for _, u := range units {
		if num, ok := strings.CutSuffix(s, u.name); ok {
			n, err := strconv.ParseUint(num, 10, 64)
			return n * u.n, err == nil && n > 0 && n <= (1<<50)/u.n
		}
	}
	return 0, false
}

func findConfig(first string) (config, error) {
	var c config
	dir, err := filepath.Abs(filepath.Dir(first))
	if err != nil {
		return c, err
	}
	for {
		path := filepath.Join(dir, "tachys.mod")
		src, err := os.ReadFile(path)
		if err == nil {
			c.path = path
			return c, c.read(string(src))
		}
		if !os.IsNotExist(err) {
			return c, err
		}
		if parent := filepath.Dir(dir); parent != dir {
			dir = parent
			continue
		}
		return c, nil
	}
}

func (c *config) read(src string) error {
	for i, line := range strings.Split(src, "\n") {
		line, _, _ = strings.Cut(line, "//")
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "module ") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		bad := func(want string) error {
			return fmt.Errorf("%s:%d: %s erwartet %s, nicht %q", c.path, i+1, key, want, value)
		}
		onOff := func(off *bool) error {
			if value != "on" && value != "off" {
				return bad("on oder off")
			}
			*off = value == "off"
			return nil
		}
		size := func(n *uint64) error {
			v, ok := parseSize(value)
			if !ok {
				return bad("eine Größe wie 64MB oder 2GB")
			}
			*n = v
			return nil
		}
		count := func(n *int) error {
			v, err := strconv.Atoi(value)
			if err != nil || v < 1 || v > 64 {
				return bad("eine Zahl von 1 bis 64")
			}
			*n = v
			return nil
		}
		var err error
		switch {
		case !found:
			err = fmt.Errorf("%s:%d: so sieht eine Zeile aus: name = wert", c.path, i+1)
		case key == "gc":
			err = onOff(&c.gcOff)
		case key == "checks":
			err = onOff(&c.checksOff)
		case key == "gc.initial":
			err = size(&c.gcInitial)
		case key == "gc.max":
			err = size(&c.gcMax)
		case key == "gc.threads":
			err = count(&c.gcThreads)
		case key == "threads":
			err = count(&c.threads)
		default:
			err = fmt.Errorf("%s:%d: unbekannte Einstellung %q", c.path, i+1, key)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// defines gibt die Einstellungen an die Laufzeit in C weiter.
func (c config) defines() []string {
	var out []string
	add := func(name string, v uint64) {
		if v > 0 {
			out = append(out, fmt.Sprintf("-D%s=%dULL", name, v))
		}
	}
	if c.gcOff {
		out = append(out, "-DTACHYS_GC_OFF")
	}
	add("TACHYS_GC_INITIAL", c.gcInitial)
	add("TACHYS_GC_MAX", c.gcMax)
	add("TACHYS_GC_THREADS", uint64(c.gcThreads))
	add("TACHYS_THREADS", uint64(c.threads))
	return out
}
