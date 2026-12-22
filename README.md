# tmpl

A fast, lightweight, zero-dependency CLI for creating files from templates — like `touch`, with tiered filename pattern matching and a built-in expression language.

## Why `tmpl`?

When working with structured file naming conventions — such as SystemVerilog modules (`alu.sv`), prefixed testbenches (`tb_alu.sv`), suffixed blocks (`eth_mac_rx.sv`), compound extensions (`alu.tb.sv`), or exact filenames (`flake.nix`) — simple last-dot extension matching isn't enough.

`tmpl` matches templates in four tiers (full filename, prefix/suffix strong match, compound extension weak match, or empty file), then evaluates `{{ ... }}` expressions with variables, environment lookups, automatic casing, string literals, and operators.

```bash
# Given ~/Templates/{.sv, tb_.sv, _rx.sv, flake.nix}:
tmpl alu.sv tb_alu.sv uart_rx.sv flake.nix notes.txt
```

- `alu.sv` → matched by `.sv` with `{{filename}}` = `alu`, `{{Filename}}` = `Alu`, `{{FILENAME}}` = `ALU`
- `tb_alu.sv` → matched by strong prefix template `tb_.sv`
- `uart_rx.sv` → matched by strong suffix template `_rx.sv`
- `flake.nix` → matched by exact filename `flake.nix`
- `notes.txt` → no matching template, created as an empty file

## Features

- **4-tier template matching** — exact filename (`flake.nix`), underscore prefix/suffix strong match (`tb_.sv`, `_rx.sv`), exact compound extension weak match (`.sv`, `.tb.sv`), and empty file fallback.
- **Built-in expression language** — supports concatenation (`+`), fallback (`|`), conditional AND (`&`), environment variables (`$USER`), and quoted string literals (`"default"`).
- **Automatic variable casing** — reference any variable in `lowercase`, `Capitalized`, or `UPPERCASE` form without defining duplicates.
- **Recursive template discovery** — organize templates into subdirectories under `~/Templates` (and symlink named templates like `module.sv -> .sv` if you prefer).
- **Inspection & evaluation modes** — list templates (`-l`), preview template matches (`-p`), evaluate a single expression (`-s`), or render a file to stdout (`-e`).
- **Safe by default** — never overwrites existing files (`O_EXCL`) unless `-f` is explicitly passed.
- **Zero external dependencies** — built solely on the Go standard library (~2.6 MB stripped binary).
- **Nix Flake & NixOS module** — reproducible multi-platform builds, sandboxed test checks, dev shell, and declarative `programs.tmpl` configuration out of the box.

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

Add to a NixOS Flake configuration using the built-in **NixOS module** (installs `tmpl` and generates `/etc/tmpl/tmpl.json` declaratively):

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
        tmpl.nixosModules.default
        {
          programs.tmpl = {
            enable = true;
            settings = {
              templates_dir = "/home/you/Templates"; # or a flake input path
              variables = {
                author = "Your Name";
                license = "MIT";
              };
            };
          };
        }
      ];
    };
  };
}
```

Or install only the package without the NixOS module:

```nix
environment.systemPackages = [
  tmpl.packages.${pkgs.stdenv.hostPlatform.system}.default
];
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
  -c string
        Config file path
  -d string
        Templates directory
  -e    Compile a file and output the result to stdout
  -f    Replace file if it exists
  -l    List available templates
  -p    Match a template to a file
  -s string
        Compile a string and output the result to stdout
```

### Examples

```bash
# Create multiple files at once
tmpl rtl/alu.sv tb/tb_alu.sv

# Pass custom variables (can be repeated)
tmpl -D PARAM=16 -D author=Julian alu.sv

# Override a built-in variable
tmpl -D filename=custom_core tb_alu.sv

# Use a custom templates directory
tmpl -d ./my-templates alu.sv
TMPL_DIR=./my-templates tmpl alu.sv

# Overwrite an existing file
tmpl -f alu.sv

# List all indexed templates
tmpl -l

# Check which template matches target paths without creating files
tmpl -p rtl/alu.sv tb/tb_eth_mac_rx.sv

# Evaluate a template expression directly
tmpl -D name=world -s '"hello " + Name'

# Render an existing file to stdout
tmpl -e draft.sv
```

### Templates Directory Resolution

`tmpl` resolves the templates directory in the following order:

1. `-d <path>` CLI flag
2. `TMPL_DIR` environment variable
3. `templates_dir` from configuration file
4. `~/Templates` (default)

## Configuration

`tmpl` supports JSON configuration files (no external dependencies required). Configuration is loaded and merged in priority order (later sources override earlier ones):

1. `/etc/tmpl/tmpl.json` — system-wide configuration (used by the NixOS module)
2. `$XDG_CONFIG_HOME/tmpl/tmpl.json` (defaults to `~/.config/tmpl/tmpl.json`) — user configuration
3. `TMPL_CONFIG` environment variable or `-c <path>` flag — explicit override (if set)

### Example `tmpl.json`

```json
{
  "templates_dir": "~/Templates",
  "variables": {
    "author": "Julian",
    "license": "MIT"
  }
}
```

| Field | Type | Description |
| :--- | :--- | :--- |
| `templates_dir` | `string` | Default directory to search for templates (supports `~` expansion) |
| `variables` | `map[string]string` | Default variables available in all templates (overridden by CLI `-D`) |

Unknown fields in `tmpl.json` are rejected so typos fail fast.

## Template Matching Rules

`tmpl` walks the templates directory recursively and indexes every file by its basename. For each target path (e.g. `rtl/tb/tb_eth_mac_rx.sv`), it extracts the basename (`tb_eth_mac_rx.sv`), stem (`tb_eth_mac_rx`), and full extension from the first dot (`.sv`), then checks in priority order:

1. **Full match** — exact basename (e.g. `flake.nix`, `Makefile`).
2. **Strong front match** — underscore-delimited prefixes from longest to shortest + extension (`tb_eth_mac_.sv` → `tb_eth_.sv` → `tb_.sv`).
3. **Strong rear match** — underscore-delimited suffixes from longest to shortest + extension (`_eth_mac_rx.sv` → `_mac_rx.sv` → `_rx.sv`).
4. **Weak match** — exact extension only (e.g. `.sv`, `.tb.sv`). Compound extensions do **not** fall back to shorter extensions (`.tb.sv` will not match `.sv`).
5. **Empty file fallback** — if nothing matches, an empty file is created.

> **Tip:** If you prefer human-readable template filenames (like `module.sv`), create a symlink in your templates directory (e.g. `ln -s module.sv .sv`) so `.sv` resolves to it.

When creating multiple files in one command, errors on one file do not stop the remaining files from being created; `tmpl` reports all errors and exits with a non-zero status.

## Template Expressions & Variables

Expressions are enclosed in `{{ ... }}`. If an expression cannot be resolved, the `{{` and `}}` delimiters are stripped and the raw inner expression is emitted.

### Built-in Variables

| Variable | Description | Example (`rtl/tb/alu.tb.sv`) |
| :--- | :--- | :--- |
| `filename` | Basename before the first dot (or full basename for dotfiles / files without dots) | `alu` |
| `fullname` | Basename including extensions | `alu.tb.sv` |
| `parent` | Name of the parent directory | `tb` |
| `grandparent` | Name of the parent's parent directory | `rtl` |
| `<custom>` | Any variable passed via `-D key=value` (takes precedence over built-ins) | `-D PARAM=16` → `16` |

### Automatic Case Variants

Any lowercase variable can also be referenced in capitalized or uppercase form automatically:

| Syntax | Transform | Example (`filename` = `alu`) |
| :--- | :--- | :--- |
| `{{filename}}` | Exact value | `alu` |
| `{{Filename}}` | First letter capitalized | `Alu` |
| `{{FILENAME}}` | All uppercase | `ALU` |

### Expressions & Operators

| Construct | Meaning | Example |
| :--- | :--- | :--- |
| `var` | Dynamic / `-D` variable | `{{filename}}` |
| `$ENV` | Environment variable | `{{$USER}}` |
| `"text"` | Quoted string literal (supports Go escapes like `\"`) | `{{"default"}}` |
| `a + b` | String concatenation | `{{"tb_" + filename}}` |
| `a \| b` | Fallback (first non-empty resolved operand) | `{{author \| $USER \| "bob"}}` |
| `a & b` | Conditional AND (emits `b` only if `a` resolved) | `{{flag & "_debug"}}` |

### Example Template

`~/Templates/.sv`:

```systemverilog
`timescale 1ns / 1ps

// Author: {{author | $USER | "anonymous"}}
// Block:  {{FILENAME}} (in {{parent}})

module {{filename}} #(
  parameter WIDTH = {{WIDTH | "32"}}
) (
  input logic aclk,
  input logic areset_n
);

endmodule
```

Running `tmpl -D WIDTH=16 rtl/alu.sv` produces:

```systemverilog
`timescale 1ns / 1ps

// Author: julian
// Block:  ALU (in rtl)

module alu #(
  parameter WIDTH = 16
) (
  input logic aclk,
  input logic areset_n
);

endmodule
```

## Development

Enter the Nix development shell (includes `go`, `delve`, `gdlv`, `golangci-lint`):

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
