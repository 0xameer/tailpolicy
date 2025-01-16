{
  pkgs ? import <nixpkgs>,
}:
let
  pkg = pkgs.callPackage ./pkg.nix { inherit pkgs; };
in
{
  tailpolicy = pkg;
  default = pkg;
}

