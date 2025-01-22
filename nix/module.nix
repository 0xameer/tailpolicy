{
  pkgs,
  lib,
  config,
  ...
}:
let
  cfg = config.services.tailpolicy;
  pkg = pkgs.callPackage ./pkg.nix { inherit pkgs; };
in
{
  options =
    let
      inherit (lib) mkEnableOption mkOption types;
    in
    {
      services.tailpolicy = {
        enable = mkEnableOption "Enable tailpolicy";

        package = mkOption {
          type = types.package;
          description = "tailpolicy package to use";
          default = pkg;
        };

        repo-url = mkOption {
          type = types.str;
          description = "Repo URL for the Tailscale policy";
        };
        repo-origin = mkOption {
          type = types.str;
          description = "Repo URL for cloning/pushing";
        };
        repo-location = mkOption {
          type = types.str;
          description = "Repo storage location";
          default = "/var/lib/tailpolicy/policy";
        };
        hostname = mkOption {
          type = types.str;
          description = "Tailnet hostname";
          default = "policy";
        };
        data-dir = mkOption {
          type = types.str;
          description = "tsnet data directory";
          default = "/var/lib/tailpolicy/tsnet";

        };
        auth-key = mkOption {
          type = types.str;
          description = "tsnet auth key";
        };
        oauth-id = mkOption {
          type = types.str;
          description = "Tailscale oauth ID";
        };
        oauth-secret = mkOption {
          type = types.str;
          description = "Tailscale oauth secret";
        };

        user = mkOption {
          type = types.str;
          default = "tailpolicy";
          description = "User account under which tailpolicy runs";
        };

        group = mkOption {
          type = types.str;
          default = "tailpolicy";
          description = "Group account under which tailpolicy runs";
        };
      };
    };
  config = lib.mkIf cfg.enable {
    users.users."${cfg.user}" = {
      home = "/var/lib/tailpolicy";
      createHome = true;
      group = "${cfg.group}";
      isSystemUser = true;
      isNormalUser = false;
      description = "user for tailpolicy service";
    };
    users.groups."${cfg.group}" = { };

    systemd.services = {
      tailpolicy = {
        enable = true;
        script =
          let
            args = [
              "--repo-url=${cfg.repo-url}"
              "--repo-location=${cfg.repo-location}"
              "--hostname=${cfg.hostname}"
              "--data-dir=${cfg.data-dir}"
              "--auth-key=${cfg.auth-key}"
              "--oauth-id=${cfg.oauth-id}"
              "--oauth-secret=${cfg.oauth-secret}"
            ];
          in
          "${cfg.package}/bin/tailpolicy ${builtins.concatStringsSep " " args}";
        wantedBy = [ "multi-user.target" ];
        after = [ "network.target" ];
        path = [
          cfg.package
        ];
        serviceConfig = {
          User = cfg.user;
          Group = cfg.group;
          Restart = "always";
          RestartSec = "15";
          WorkingDirectory = "/var/lib/tailpolicy";
        };
      };
    };
  };
}
