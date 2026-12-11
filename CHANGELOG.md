# Changelog

## 0.2.0 (2026-12-11)

### ⚠ BREAKING CHANGES

* `RemoveOrganisation`, `BiasIP` and `CurrentCarrier` are now `bool`, and `IsPobox` and `IsBusiness` are `*bool` (nil leaves the filter unset, `new(false)` excludes). Replace `"true"` with `true`.

### Features

* Take on/off query parameters as bool

## 0.1.3 (2026-12-04)

### Features

* Email and phone test values across specs, SDKs, docs and skills

## 0.1.2 (2026-12-04)

### Bug Fixes

* Export the SDK audit spec fixes

## 0.1.1 (2026-12-03)

### Bug Fixes

* Regenerate from the spec, UK suggestion first in hits

## 0.1.0 (2026-11-30)

### Features

* Add the Ideal Postcodes Go SDK
* Add the Go SDK
* Show each example on pkg.go.dev as an Example function

### Bug Fixes

* Drop markdown backquotes from Go doc comments
