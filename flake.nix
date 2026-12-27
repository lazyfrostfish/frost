{
  description = "Orbit development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
    in
    {
      devShells = nixpkgs.lib.genAttrs systems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          # mygo loads the Linux desktop libraries dynamically via purego.
          desktopLibs = pkgs.lib.makeLibraryPath (
            with pkgs;
            [
              gtk4
              gdk-pixbuf
              glib
              cairo
              pango
              fontconfig
              harfbuzz
              libx11
              libglvnd
              libepoxy
              vulkan-loader
            ]
          );
        in
        {
          default = pkgs.mkShellNoCC {
            packages = with pkgs; [
              go_1_27
              git
            ];
            CGO_ENABLED = "0";
            shellHook = pkgs.lib.optionalString pkgs.stdenv.hostPlatform.isLinux ''
              export LD_LIBRARY_PATH="${desktopLibs}''${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
            '';
          };
        }
      );
    };
}
