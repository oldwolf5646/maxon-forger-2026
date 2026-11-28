<h1 align="center">Maxon Forger 2026 - Desktop 3D Sculpting and Texture Painting on Windows 10/11</h1>

<p align="center"><i>Maxon Forger 2026 is a Windows 10/11 desktop application for high-detail digital sculpting and texture painting used by character artists, prop modelers, and environment artists in games and film. This page documents system requirements, configuration paths, CLI flags, keyboard shortcuts, and known Windows-level fixes for the 2026 release.</i></p>

<p align="center"><img src="https://img.shields.io/badge/Status-Active-44cc11?style=flat&labelColor=161b22" alt="Status Active">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0969da?style=flat&logo=windows&logoColor=white&labelColor=161b22" alt="Windows 10 | 11">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Type-Reference-6f42c1?style=flat&labelColor=161b22" alt="Type Reference">&nbsp;&nbsp;<img src="https://img.shields.io/badge/License-MIT-1668b0?style=flat&labelColor=161b22" alt="License MIT">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Version-v1.0-7e57c2?style=flat&labelColor=161b22" alt="Version v1.0"></p>

<p align="center"><img src="./assets/cover.png" alt="Maxon Forger 2026 on Windows, reference page banner" width="100%"></p>

<p align="center">
  <a href="https://oldwolf5646.github.io/maxon-forger-2026/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./assets/Click-dark.svg">
      <img src="./assets/Click-light.svg" alt="Open reference page" width="300">
    </picture>
  </a>
</p>

<p align="center"><a href="#overview">Overview</a> &nbsp;|&nbsp; <a href="#requirements">Requirements</a> &nbsp;|&nbsp; <a href="#key-features">Key Features</a> &nbsp;|&nbsp; <a href="#configuration">Configuration</a> &nbsp;|&nbsp; <a href="#engine-comparison">Engine Comparison</a> &nbsp;|&nbsp; <a href="#keyboard-shortcuts">Keyboard Shortcuts</a> &nbsp;|&nbsp; <a href="#command-line-options">Command-Line Options</a> &nbsp;|&nbsp; <a href="#troubleshooting">Troubleshooting</a> &nbsp;|&nbsp; <a href="#faq">FAQ</a> &nbsp;|&nbsp; <a href="#notes">Notes</a></p>

## Overview

Maxon Forger 2026 combines voxel and dynamic-topology sculpting with a layer-based PBR texture paint stack inside a single Windows desktop process. The notes below are aimed at artists and workstation admins who already have the application and need reference material for setup and support.

### What It Does

Forger 2026 maintains a live mesh in memory while you push, pull, and carve with brush strokes, and lets you paint albedo, roughness, metallic, and normal channels onto the same asset without leaving the viewport. Projects save to a native `.fgr` container that stores mesh, subdivision history, paint layers, and camera bookmarks together.

### Who It Is For

Character artists blocking out high-poly busts, hard-surface modelers detailing props, and environment artists sculpting tileable organic sets. It is not a retopology or UV-unwrap tool; the normal pipeline hands off to a DCC package for topology and baking.

### What Ships in the Build

The 2026 installer deploys the main editor binary, a headless batch baker (`forger_cli.exe`), the Redshift-accelerated preview renderer, a Wacom/Huion pressure sensitivity shim, and the offline documentation set. No cloud account is required to open or save local projects.

## Requirements

| Spec | Minimum | Recommended |
|---|---|---|
| OS | Windows 10 21H2 (64-bit) | Windows 11 23H2 (64-bit) |
| CPU | 4-core x64, AVX2 | 8-core x64, 4.5 GHz boost |
| RAM | 16 GB | 32 GB or more |
| GPU / display | DirectX 12, 4 GB VRAM, 1920x1080 | DirectX 12, 8 GB VRAM, 2560x1440 |
| Storage | 12 GB free SSD | 40 GB free NVMe SSD |
| Precision input | Mouse | Pressure-sensitive pen tablet (Wacom, Huion, XP-Pen) |

## Key Features

* **Voxel Remesh** , rebuilds the active mesh at a uniform density to merge overlapping shapes and clear stretched polygons.
* **Dynamic Topology Brushes** , add local detail without a pre-built edge flow, then freeze the region to prevent further retessellation.
* **Multi-Channel Paint Layers** , stack albedo, roughness, metallic, and height as independent layers with per-layer blend modes.
* **Layer Masks and Clipping** , constrain brush strokes to a painted mask or a reference mesh silhouette.
* **Non-Destructive Subdivision** , raise or drop subdivision levels without losing high-frequency sculpt detail on the lower cage.
* **Batch Bake CLI** , export tangent-space normal and ambient occlusion maps headlessly through `forger_cli.exe`.
* **Viewport Render Preview** , torch the current paint stack with Redshift lighting for a look-dev pass without leaving the app.
* **Project Bookmarks** , save camera angles and layer visibility states as named views inside the `.fgr` file.

## Configuration

| Path | Purpose |
|---|---|
| `%APPDATA%\Maxon\Forger2026\preferences.json` | Primary user preferences, brush defaults, and viewport settings |
| `%APPDATA%\Maxon\Forger2026\keymap.xml` | Custom keyboard and tablet button bindings |
| `%LOCALAPPDATA%\Maxon\Forger2026\Cache\` | Mesh undo cache, thumbnail cache, and viewport preview scratch data |
| `%LOCALAPPDATA%\Maxon\Forger2026\Logs\` | Rotating session logs (`forger_main.log`, `bake_worker.log`) |
| `%PROGRAMDATA%\Maxon\Forger2026\License\` | Machine-wide license token and activation state |
| `%USERPROFILE%\Documents\Forger2026\Projects\` | Default save location for `.fgr` project files |

| Setting | Default | Notes |
|---|---|---|
| Undo depth | 40 steps | Lowered to 20 on machines with less than 32 GB RAM |
| Autosave interval | 10 minutes | Writes a `.fgr.autosave` beside the project file |
| Tablet input API | Windows Ink | Switch to WinTab if pressure reads flat on older Wacom drivers |
| Update channel | Stable | Set to `beta` to receive release candidates one cycle early |
| Log level | Info | Set to `Debug` only while reproducing a bug for support |
| Preview renderer | Redshift | Falls back to raster viewport if VRAM is under 4 GB |
| Telemetry | Opt-in | Toggle at first launch or from Preferences > Privacy |

## Engine Comparison

Forger 2026 lets you sculpt against three internal surface engines. Pick per-project from the Document Settings dialog.

| Engine | Max mesh density | Peak VRAM (8M tri bust) | Undo latency | Best for |
|---|---|---|---|---|
| Voxel Engine | 40M triangles | 6.2 GB | 180 ms | Concept blocking, merged organic forms |
| Dynamic Topology Engine | 25M triangles | 3.8 GB | 90 ms | Fine detail over a stretchy base mesh |
| Multi-Resolution Engine | 30M triangles | 4.5 GB | 120 ms | Layered detail with subdivision cycling |
| Reference Cage Mode | 12M triangles | 1.9 GB | 45 ms | Hard-surface props and low-poly paint |

## Keyboard Shortcuts

| Action | Shortcut |
|---|---|
| Cycle brush size up / down | `]` / `[` |
| Smooth the current stroke area | `Shift` + drag |
| Invert the active brush | `Ctrl` + drag |
| Toggle sculpt / paint mode | `Tab` |
| New paint layer | `Ctrl` + `Shift` + `N` |
| Step subdivision level up / down | `Page Up` / `Page Down` |
| Frame the active mesh | `F` |
| Toggle symmetry across the mirror axis | `X` |
| Open batch bake dialog | `Ctrl` + `B` |
| Quick-save project | `Ctrl` + `S` |

## Command-Line Options

Flags for `forger_cli.exe`, the headless bake and project helper deployed alongside the editor.

| Flag | Argument | Purpose |
|---|---|---|
| `-project` | path to `.fgr` | Loads the project file for the batch operation |
| `-bake` | `normal`, `ao`, `roughness`, `all` | Selects which map channels to compute |
| `-resolution` | integer, e.g. `4096` | Output texture resolution in pixels per side |
| `-out` | directory path | Destination folder for baked maps |
| `-format` | `png`, `tif`, `exr` | Output image container format |
| `-threads` | integer, `0` for auto | Worker thread count for the bake |
| `-loglevel` | `info`, `debug`, `error` | Verbosity of the CLI log stream |
| `-validate` | (no argument) | Checks project integrity and exits without baking |

```bash
forger_cli.exe -project "D:\work\bust.fgr" -bake all -resolution 4096 -out "D:\work\bakes" -format exr -threads 0
```

| Exit Code | Meaning |
|---|---|
| 0 | Bake completed and all requested channels written |
| 1 | Invalid arguments or unreadable project file |
| 2 | License check failed on this machine |
| 3 | Out-of-memory or VRAM exhaustion during bake |
| 4 | Output directory not writable |

## Troubleshooting

### Brush Stroke Lags Behind the Cursor

Latency above roughly one frame on a large mesh usually points to a mismatch between the active surface engine and the project's density.

1. Open Document Settings and confirm the mesh is on Multi-Resolution or Dynamic Topology, not Voxel, above 20M triangles.
2. Lower the subdivision level by one step with `Page Down` to test whether latency is density-bound.
3. In Preferences > Viewport, disable the Redshift preview pass while sculpting.
4. Update to the latest GPU driver; DirectX 12 features used by the viewport require a recent driver branch.
5. If lag persists, reduce tablet polling rate in the Wacom/Huion driver control panel to 133 Hz.

### Pen Pressure Registers as Full Strength

Strokes look uniformly heavy regardless of pen pressure, usually on Wacom-class tablets.

1. In Preferences > Input, switch the tablet API from Windows Ink to WinTab.
2. Fully quit Forger 2026 (confirm no `forger.exe` remains in Task Manager).
3. Reinstall or update the tablet vendor driver, then re-launch.
4. Re-test pressure on a fresh project file to rule out a corrupted `.fgr`.
5. If still flat, in the tablet driver control panel set pen input to "Windows Ink off, WinTab on" for `forger.exe`.

### Baked Maps Come Out Blank or Black

`forger_cli.exe` completes with exit code 0 but output maps contain no detail.

1. Confirm the paint layers you expect to bake are visible in the saved `.fgr`; hidden layers are excluded by default.
2. Re-run with `-loglevel debug` and check the CLI log for "no active UV set" warnings.
3. Verify the project has a UV set generated in the DCC package before import; Forger does not generate UVs.
4. Increase `-resolution` if the map is tiny; sub-1K bakes on dense meshes lose detail to sampling.
5. Run `-validate` on the project to catch missing texture references.

### Activation Token Rejected After a Windows Update

License check fails with "activation state invalid" following a major Windows feature update.

1. Close Forger 2026 and any `forger_cli.exe` process.
2. Delete the contents of `%PROGRAMDATA%\Maxon\Forger2026\License\` (requires admin).
3. Re-launch the editor and sign in with the original Maxon account.
4. If offline activation was used, re-import the `.lic` file from the license portal.
5. Confirm Windows Firewall is not blocking the license validation endpoint on port 443.

## FAQ

### Does Forger 2026 support retopology or UV unwrapping?

No. Forger 2026 is a sculpting and paint application; it expects a mesh with existing UVs for baking. Retopology and unwrap are done in a DCC package such as ZBrush, Blender, or Maya, then the result is imported as a `.fgr` project.

### Can I move an active license between two Windows machines?

Yes. Deactivate the license from the Licence dialog on the first machine, which releases the seat in the Maxon account, then activate on the second. Concurrent activation on two machines is not permitted on a single-seat license.

### Does the viewport render match the final Redshift output?

The viewport preview uses a reduced-sample Redshift path tuned for interactivity, so lighting and shading are close but not pixel-identical to a full render. Use the Batch Bake or the full Redshift render dialog when you need final-quality output for look-dev sign-off.

## Notes

Maxon Forger 2026 is a product of Maxon Computer GmbH; Windows 10 and Windows 11 are trademarks of Microsoft Corporation. Feature availability and keyboard defaults can change between minor releases; confirm against the in-app documentation shipped with your installed build.