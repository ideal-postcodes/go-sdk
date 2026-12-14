# Changelog

## 0.3.1 (2026-12-14)

### Features

* Export C# code samples, SERP records and LicenseeUpdate

## 0.3.0 (2026-12-11)

### ⚠ BREAKING CHANGES

* UpdateKeyDetailsBody's DailyLimit, MonthlyLimit, IndividualLimit, Notifications and Datasets, and the licensee bodies' Daily, are now structs rather than maps. Set a limit with Value(1000), remove it with Null[int](), or leave it unset to keep it.

### Features

* Type the nested settings of key and licensee updates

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
