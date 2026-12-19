package template

import (
	"slices"
	"testing"
)

func TestStrongMatches(t *testing.T) {
	tests := []struct {
		name           string
		fileName       string
		startFromFront bool
		want           []string
	}{
		{
			name:           "front matches longest to shortest",
			fileName:       "tb_eth_mac_rx",
			startFromFront: true,
			want:           []string{"tb_eth_mac_", "tb_eth_", "tb_"},
		},
		{
			name:           "rear matches longest to shortest",
			fileName:       "tb_eth_mac_rx",
			startFromFront: false,
			want:           []string{"_eth_mac_rx", "_mac_rx", "_rx"},
		},
		{
			name:           "single segment without separator",
			fileName:       "alu",
			startFromFront: true,
			want:           []string{},
		},
		{
			name:           "empty filename",
			fileName:       "",
			startFromFront: true,
			want:           []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := strongMatches(tc.fileName, tc.startFromFront)
			if !slices.Equal(got, tc.want) {
				t.Errorf("strongMatches(%q, %v) = %q, want %q", tc.fileName, tc.startFromFront, got, tc.want)
			}
		})
	}
}

func TestEmit(t *testing.T) {
	templates := map[string]string{
		"flake.nix":  "/tpl/flake.nix",
		"Makefile":   "/tpl/Makefile",
		"tb_eth_.sv": "/tpl/tb_eth_.sv",
		"tb_.sv":     "/tpl/tb_.sv",
		"_rx.sv":     "/tpl/_rx.sv",
		"_pkg.sv":    "/tpl/_pkg.sv",
		".sv":        "/tpl/.sv",
		".tb.sv":     "/tpl/.tb.sv",
	}

	tests := []struct {
		name       string
		outputPath string
		want       string
	}{
		{
			name:       "full exact match",
			outputPath: "project/flake.nix",
			want:       "/tpl/flake.nix",
		},
		{
			name:       "full exact match without extension",
			outputPath: "Makefile",
			want:       "/tpl/Makefile",
		},
		{
			name:       "strong front match prefers longest prefix",
			outputPath: "tb/tb_eth_mac.sv",
			want:       "/tpl/tb_eth_.sv",
		},
		{
			name:       "strong front match shorter prefix",
			outputPath: "tb/tb_alu.sv",
			want:       "/tpl/tb_.sv",
		},
		{
			name:       "strong rear match",
			outputPath: "rtl/uart_rx.sv",
			want:       "/tpl/_rx.sv",
		},
		{
			name:       "front match takes priority over rear match",
			outputPath: "tb_uart_rx.sv",
			want:       "/tpl/tb_.sv",
		},
		{
			name:       "weak match by simple extension",
			outputPath: "rtl/alu.sv",
			want:       "/tpl/.sv",
		},
		{
			name:       "weak match by compound extension",
			outputPath: "tb/alu.tb.sv",
			want:       "/tpl/.tb.sv",
		},
		{
			name:       "no fallback from unknown compound extension to shorter extension",
			outputPath: "rtl/uart.pkg.sv",
			want:       "",
		},
		{
			name:       "file without extension does not match unrelated Makefile",
			outputPath: "README",
			want:       "",
		},
		{
			name:       "unknown extension returns empty match",
			outputPath: "notes.xyz",
			want:       "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Emit(tc.outputPath, templates)
			if err != nil {
				t.Fatalf("Emit(%q) unexpected error: %v", tc.outputPath, err)
			}
			if got != tc.want {
				t.Errorf("Emit(%q) = %q, want %q", tc.outputPath, got, tc.want)
			}
		})
	}

	t.Run("errors on invalid arguments", func(t *testing.T) {
		if _, err := Emit("", templates); err == nil {
			t.Error("expected error for empty outputPath")
		}
		if _, err := Emit("alu.sv", nil); err == nil {
			t.Error("expected error for nil templates map")
		}
	})
}
