# Working on Vaporwave Endless 3D: `ios` branch

This branch is the native iOS app. The Windows program is on `main`; they are maintained separately.

## Git workflow (the owner's standing instruction)

- **Always commit and push** every change when the work is done; don't wait to be asked.
- iOS work is committed and pushed **directly to the `ios` branch**; Windows work goes directly to `main`. No pull requests.
- Commit author email must be `johnwalkr@users.noreply.github.com`; GitHub rejects pushes that expose a private address.

## Layout

- Root `*.go`: the shared core as `package vaporwave` (on `main` it is `package main`). `mobile.go` is the iOS facade, `capi/` the C API built with `-buildmode=c-archive`.
- `ios/`: Swift app, generated `Shaders.metal`, XcodeGen `project.yml`, `build-go.sh`, `setup.sh`.

## Building and checking

- `go vet ./...` and `go test -run 'TestMetalShaders|TestMobileFacade' .` (fast). `go test .` runs everything (about 2 minutes).
- `Shaders.metal` is generated from the GLSL in `gl.go`: after changing shaders run `UPDATE_SHADERS=1 go test -run TestMetalShaders .`
- C API check on Linux: `go build -buildmode=c-archive -o /tmp/libve3d.a ./capi`.
- Swift and Metal can't be compiled here; the GitHub Actions workflow builds the app for the simulator on macOS. Ask the owner to build in Xcode for anything that needs a device.
- `sh scripts/mac-build.sh` on the Mac does everything in one step: pull, Go core, XcodeGen, signed build, IPA in `ios/build/`, install on the plugged-in iPhone. Its logs go to iCloud Drive `macos-logs/vaporwave-endless-3d/` (`build.log`, `install.log`); on the Windows PC that is `%USERPROFILE%iCloudDrivemacos-logsaporwave-endless-3d`. It skips the build when nothing the app is built from has changed (`VE3D_REBUILD=1` forces it) and asks for the phone to be unlocked before installing. It cannot be run for real from Windows or Linux; `sh tests/mac-build-test.sh` checks its decisions with stand-in tools.
- The app icon (`ios/App/Assets.xcassets/AppIcon.appiconset/icon-1024.png`) is a frame from the CPU renderer: `go run ./cmd/icon -out <that file>` (Mac or Linux; `icon.go` holds the picture, the defaults in `cmd/icon` are the committed icon).
- Linux harness: `go build -o ve3d_test ./cmd/ve3d-test && ./ve3d_test -h`; `-gpu` compares OpenGL with the CPU renderer.
