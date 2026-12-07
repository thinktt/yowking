# Pre-Rook Kingworker on Zen

Verified on December 7, 2026. Four workers, `yowking-01` through `yowking-04`, were running the same image with no mounted files. [The Compose file](../deploy/compose.staging.yaml) matches Zen’s configuration. It references `deploy/env/king.env` for local settings.

- Image tag `zen:5000/yowking:staging`
- Registry digest `sha256:331a1bd65b4fb61c4938aebe015c243e0775372819052ce3be01f8b72da13c7e`
- Kingworker and `enginewrap.exe` were built with Go 1.25.0 from [YowKing `21bdf0e`](https://github.com/thinktt/yowking/commit/21bdf0e6c7f42076eda5fe0849235abdd4702cd4). Both binaries report a clean source tree.
- Zen’s YowAPI binary was built from [YowAPI `45938f7`](https://github.com/thinktt/yowapi/commit/45938f76617da7f6bc7366b4242e98595abe3a16).

The worker launches `/usr/bin/wine enginewrap.exe`. The bundled 32-bit `TheKing350.exe` has SHA-256 `445d6e7bbc871f279ecc4413fd8c68c9dc5f6f5d58991ce46a92999d8eee12f9`, which differs from both the stock Chessmaster 11 executable and the local `dist` executable. The baked-in calibration matches [the KingWC Wizard preset](../deploy/clockTimes.kingwc-wizard-14223.json) byte for byte. Its values are Easy 6637, Hard 9483, and GM 14223.
