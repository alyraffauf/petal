{
  perSystem = {
    pkgs,
    config,
    ...
  }: let
    claudeAdapter = pkgs.claude-agent-acp.overrideAttrs (old: {
      # Use the CLI discovered at runtime instead of nixpkgs's claude-code or
      # the platform-specific binary vendored by claude-agent-sdk. Version
      # 0.100.0 predates the replay_complete boundary in the ACP v2 draft.
      postInstall =
        ''
          rm -rf "$out/lib/node_modules/@agentclientprotocol/claude-agent-acp/node_modules/@anthropic-ai/claude-agent-sdk-"*
        ''
        + pkgs.lib.optionalString (old.version == "0.100.0") ''
          substituteInPlace "$out/lib/node_modules/@agentclientprotocol/claude-agent-acp/dist/v2/agent.js" \
            --replace-fail 'const result = await restore();' 'const result = await restore();
              await this.send({ sessionId, update: { sessionUpdate: "replay_complete" } });'
        '';
    });

    codexAdapter = pkgs.codex-acp.overrideAttrs (old: {
      # Keep nixpkgs's Codex for the adapter's integration tests only.
      # Darwin skips those tests, so it needs no build-time CLI either.
      env = removeAttrs (old.env or {}) (pkgs.lib.optional (!(old.doCheck or false)) "CODEX_PATH");
      postInstall = ''
        rm -rf "$out/lib/node_modules/@agentclientprotocol/codex-acp/node_modules/@openai/codex"*
        rm -f "$out/lib/node_modules/@agentclientprotocol/codex-acp/node_modules/.bin/codex"
      '';
    });
  in {
    packages.default = config.packages.petal;
    packages.petal = pkgs.buildGoModule {
      pname = "petal";
      version = "0-unstable";
      src = pkgs.lib.fileset.toSource {
        root = ../..;
        fileset = pkgs.lib.fileset.unions [
          ../../internal/tui/testdata
          ../../internal/tui/orchid.png
          ../../internal/sessions/migrations
          (pkgs.lib.fileset.fileFilter (
              file:
                file.hasExt "go" || builtins.elem file.name ["go.mod" "go.sum" "LICENSE.md"]
            )
            ../..)
        ];
      };
      vendorHash = "sha256-lJ8+MVvmAgh8iuOA5LnXPXytCXbWJl1xvNVpFxWoTYM=";
      # Both ACP bridges use the user's installed CLIs, discovered at runtime.
      ldflags = [
        "-X petal/internal/routing.bundledCodex=${pkgs.lib.getExe codexAdapter}"
        "-X petal/internal/routing.bundledClaude=${pkgs.lib.getExe claudeAdapter}"
      ];
      env.CGO_ENABLED = "0";
      postInstall = ''
        install -Dm444 LICENSE.md "$out/share/licenses/petal/LICENSE.md"
      '';
      meta.license = pkgs.lib.licenses.mit;
      meta.mainProgram = "petal";
    };
  };
}
