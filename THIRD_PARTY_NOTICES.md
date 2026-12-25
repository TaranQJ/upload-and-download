# Third-Party Notices

This project (玖夜网盘) is a modified version of
[FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser) and is distributed
under the Apache License, Version 2.0 (see `LICENSE`). The original copyright and
license notices are retained.

> FileBrowser Quantum is used solely for attribution. This is an independent modified
> version and is not affiliated with or endorsed by the upstream project. The
> "FileBrowser Quantum" name and its original logo/trademarks are not used as the
> branding of this modified version.

## Modifications

All modified source files in this repository are modified versions of the original
FileBrowser Quantum project. The main modifications include:

- Rebranding to 玖夜网盘 (Jiuye Netdisk) with a newly designed original logo,
  favicon, login icon and PWA icons.
- Chinese localization and translation fixes, plus a custom light UI theme
  (Baidu Netdisk-inspired file listing, sidebar, toolbar and settings UI).
- Public download homepage redirect (`frontend.publicShareHash`) and read-only
  anonymous share homepage.
- Offline visitor statistics: traffic source, IP geolocation, visit time, daily
  PV/UV/download counts, visitor records and CSV export, stored in SQLite.
- UI feature adjustments and removal of unused/unavailable features (such as the
  Activity Viewer and storage quota UI).
- Default preference adjustments and deployment/build scripts for Windows.

## ip2region

- Project: https://github.com/lionsoul2014/ip2region
- License: Apache License, Version 2.0
- Usage: offline IP geolocation database `ip2region_v4.xdb` embedded in the backend
  binary (`backend/internal/visitorstats/ip2region_v4.xdb`) via
  `github.com/lionsoul2014/ip2region/binding/golang`.
- Note: IP location data is provided for approximate region display only. Accuracy
  and completeness are not guaranteed by the upstream project.

## Other third-party components

This software is built using third-party open-source Go modules and frontend npm
packages (see `backend/go.mod` and `frontend/package.json`). Those components remain
under their respective licenses and copyright notices; the repository does not
remove or alter their license notices. If you redistribute the binary to third
parties, you should keep this file and `LICENSE` together with the binary and, for
strict compliance, include the license notices of the embedded third-party packages.
