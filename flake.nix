{
  description = "ne Rugaysya Bot and minimal Linux amd64 container";

  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      imageSystem = "x86_64-linux";
      pkgs = nixpkgs.legacyPackages.${imageSystem};
      bot = self.packages.${imageSystem}.default;
      caBundle = "${pkgs.cacert}/etc/ssl/certs/ca-no-trust-rules-bundle.crt";

      # Copy files, not symlinks into the store: no Nix runtime closure is needed.
      containerRoot =
        pkgs.runCommand "nerugaysyabot-root"
          {
            nativeBuildInputs = [ pkgs.upx ];
            allowedReferences = [ ];
          }
          ''
            mkdir -p "$out/bin" "$out/etc/ssl/certs" "$out/data" "$out/tmp"
            cp ${bot}/bin/neRugaysyaBot "$out/bin/nerugaysyabot"
            chmod u+w "$out/bin/nerugaysyabot"
            upx --ultra-brute --lzma "$out/bin/nerugaysyabot"
            upx --test "$out/bin/nerugaysyabot"
            # Keep every standard PEM trust anchor, but omit human-readable labels.
            awk '/^-----BEGIN CERTIFICATE-----$/,/^-----END CERTIFICATE-----$/' \
              ${caBundle} > "$out/etc/ssl/certs/ca-certificates.crt"
          '';
    in
    {
      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go_1_27
              gopls
            ];
          };
        }
      );

      packages = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.buildGo127Module {
            pname = "NeRugaysyaBot";
            version = "0.0.1";
            src = nixpkgs.lib.fileset.toSource {
              root = ./.;
              fileset = nixpkgs.lib.fileset.unions [
                ./go.mod
                ./go.sum
                (nixpkgs.lib.fileset.fileFilter (file: file.hasExt "go") ./.)
              ];
            };
            vendorHash = "sha256-fws/s4VtJ9Uexk+djA1CGhEjljfCdYbGICLRTSZSiUo=";
            subPackages = [ "." ];
            env.CGO_ENABLED = "0";
            tags = [
              "netgo"
              "osusergo"
              "stdjson"
            ];
            ldflags = [
              "-s"
              "-w"
            ];
            # buildGoModule also sets -trimpath and an empty build ID.
          };
        }
        // nixpkgs.lib.optionalAttrs (system == imageSystem) {
          inherit containerRoot;
          image = pkgs.dockerTools.buildImage {
            name = "sakameow/nerugaysyabot";
            tag = "latest";
            architecture = "amd64";
            copyToRoot = containerRoot;
            # The Nix store normalizes permissions; restore writable directories in the layer.
            extraCommands = ''
              chmod 755 data
              chmod 1777 tmp
            '';
            config = {
              Entrypoint = [ "/bin/nerugaysyabot" ];
              WorkingDir = "/data";
              Env = [
                "DB_PATH=/data/stats.db"
                "METRICS_ADDR=:2112"
                "SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt"
              ];
              ExposedPorts."2112/tcp" = { };
            };
          };
        }
      );

      checks.${imageSystem}.image =
        pkgs.runCommand "nerugaysyabot-image-check"
          {
            nativeBuildInputs = [
              pkgs.python3
              pkgs.binutils
              pkgs.upx
            ];
          }
          ''
            python ${./tests/image.py} ${self.packages.${imageSystem}.image} ${caBundle}
            touch "$out"
          '';
    };
}
