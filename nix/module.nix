self:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.programs.tmpl;
  jsonFormat = pkgs.formats.json { };
  configAttrs = lib.filterAttrs (_: v: v != null && v != { }) cfg.settings;
in
{
  options.programs.tmpl = {
    enable = lib.mkEnableOption "tmpl file template CLI";
    package = lib.mkOption {
      description = "The tmpl package to install.";
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
    };
    settings = lib.mkOption {
      description = "Configuration written to /etc/tmpl/tmpl.json.";
      type = lib.types.submodule {
        options = {
          templates_dir = lib.mkOption {
            description = "The directory where tmpl should look for templates.";
            type = lib.types.nullOr (lib.types.either lib.types.path lib.types.str);
            default = null;
          };
          variables = lib.mkOption {
            description = "Default custom variables available in all templates.";
            type = lib.types.attrsOf lib.types.str;
            default = { };
          };
        };
      };
      default = { };
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ cfg.package ];
    environment.etc."tmpl/tmpl.json" = lib.mkIf (configAttrs != { }) {
      source = jsonFormat.generate "tmpl.json" configAttrs;
    };
  };
}
