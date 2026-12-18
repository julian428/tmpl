# tmpl

A fast, lightweight, zero-dependency CLI for creating files from templates — like `touch`, with compound-extension matching and variable substitution.

## Why `tmpl`?

When creating files with compound extensions such as SystemVerilog modules (`alu.sv`), testbenches (`alu.tb.sv`), and packages (`uart.pkg.sv`), simple last-dot extension matching isn't enough. `tmpl` matches templates by exact filename or full compound extension, renders placeholders, and falls back to creating an empty file when no template matches.

```bash
# Given ~/Templates/{module.sv, module.tb.sv, flake.nix}:
tmpl alu.sv alu.tb.sv flake.nix notes.txt
```

- `alu.sv` → rendered from `module.sv` with `{{filename}}` = `alu`
- `alu.tb.sv` → rendered from `module.tb.sv` with `{{filename}}` = `alu`
- `flake.nix` → matched by exact filename `flake.nix`
- `notes.txt` → no matching template, created as an empty file

## Features

- **Compound-extension aware** — distinguishes `.tb.sv`, `.pkg.sv`, and `.sv` without unintended fallbacks.
- **Exact filename priority** — files like `flake.nix` or `Makefile` take precedence over extension matches.
- **Recursive template discovery** — organize templates into subdirectories under `~/Templates`.
- **Safe by default** — never overwrites existing files (`O_EXCL`) unless `-f` is explicitly passed.
- **Built-in & custom variables** — substitute `{{filename}}`, `{{date}}`, and arbitrary `-D key=value` pairs in a single non-recursive pass.
- **Code-safe rendering** — unknown placeholders and language syntax containing braces (e.g. SystemVerilog `{{4{a}}, b}`) are left untouched.
- **Zero external dependencies** — built solely on the Go standard library (~1.7 MB stripped binary).
- **Nix Flake ready** — reproducible multi-platform builds, sandboxed test checks, and dev shell out of the box.

## Installation

### Nix (Flakes)

Run directly without installing:

```bash
nix run github:julian428/tmpl -- -h
```

Install into your user profile:

```bash
nix profile install github:julian428/tmpl
```

Add to a NixOS Flake configuration:

```nix
# flake.nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    tmpl.url = "github:julian428/tmpl";
  };

  outputs = { nixpkgs, tmpl, ... }: {
    nixosConfigurations.myhost = nixpkgs.lib.nixosSystem {
      system = "x86_64-linux";
      modules = [
        ({ pkgs, ... }: {
          environment.systemPackages = [
            tmpl.packages.${pkgs.system}.default
          ];
        })
      ];
    };
  };
}
```

### Go

```bash
go install github.com/julian428/tmpl@latest
```

### From Source

```bash
git clone https://github.com/julian428/tmpl.git
cd tmpl
go build -ldflags="-s -w" .
```

## Usage

```text
Usage: tmpl [options] <files>

Options:
  -D value
        Defines custom variable: -D var=value
  -d string
        Templates directory
  -f    Replace file if it exists
  -l    List available templates
```

### Examples

```bash
# Create multiple files at once
tmpl rtl/alu.sv tb/alu.tb.sv

# Pass custom variables (can be repeated)
tmpl -D PARAM=16 -D author=Julian alu.sv

# Override a built-in variable
tmpl -D filename=custom_core alu.tb.sv

# Use a custom templates directory
tmpl -d ./my-templates alu.sv
TMPL_DIR=./my-templates tmpl alu.sv

# Overwrite an existing file
tmpl -f alu.sv

# List available templates
tmpl -l
```

### Templates Directory Resolution

`tmpl` resolves the templates directory in the following order:

1. `-d <path>` CLI flag
2. `TMPL_DIR` environment variable
3. `~/Templates` (default)

## Template Matching Rules

For each target path (e.g. `rtl/tb/alu.tb.sv`), `tmpl` extracts the basename (`alu.tb.sv`) and everything from the first `.` onward (`.tb.sv`), then checks the indexed templates directory:

1. **Exact filename match** — e.g. `flake.nix` matches `flake.nix`, `Makefile` matches `Makefile`.
2. **Exact extension match** — e.g. `alu.tb.sv` matches any template whose extension from the first dot is `.tb.sv` (such as `module.tb.sv`). Compound extensions do **not** fall back to shorter ones (`.tb.sv` will not fall back to `.sv`).
3. **Empty file fallback** — if no template matches, an empty file is created.

When creating multiple files in one command, errors on one file (such as an already existing file) do not stop the remaining files from being created; `tmpl` reports all errors and exits with a non-zero status.

## Template Variables

Placeholders use `{{name}}` syntax. All substitutions are performed in a single pass, so substituted values are never recursively re-expanded, and unrecognized placeholders are preserved verbatim.

| Variable | Description | Example (`rtl/alu.tb.sv`) |
| :--- | :--- | :--- |
| `{{filename}}` | Basename before the first dot (or full basename for dotfiles / files without dots) | `alu` |
| `{{FILENAME}}` | Uppercase `{{filename}}` | `ALU` |
| `{{fullname}}` | Basename including extensions | `alu.tb.sv` |
| `{{FULLNAME}}` | Uppercase `{{fullname}}` | `ALU.TB.SV` |
| `{{date}}` | Current date (`YYYY-MM-DD`) | `2026-12-18` |
| `{{time}}` | Current time (`HH:MM:SS`) | `14:30:05` |
| `{{datetime}}` | Current date and time (`YYYY-MM-DD HH:MM:SS`) | `2026-12-18 14:30:05` |
| `{{<custom>}}` | Any variable supplied via `-D key=value` (takes precedence over built-ins) | `-D PARAM=16` → `16` |

### Example Template

`~/Templates/module.sv`:

```systemverilog
`timescale 1ns / 1ps

module {{filename}} #(
  parameter WIDTH = {{WIDTH}}
) (
  input logic aclk,
  input logic areset_n
);

endmodule
```

Running `tmpl -D WIDTH=32 alu.sv` produces:

```systemverilog
`timescale 1ns / 1ps

module alu #(
  parameter WIDTH = 32
) (
  input logic aclk,
  input logic areset_n
);

endmodule
```

## Development

Enter the Nix development shell (includes `go`, `delve`, `gdlv`):

```bash
nix develop
```

Run tests with coverage:

```bash
go test -v -cover ./...
```

Build and verify the Nix package (runs `go test` in the Nix sandbox):

```bash
nix build
./result/bin/tmpl -h
```

## License

[MIT](LICENSE)
