# WallHue Flutter app

Feed-first Flutter client for the WallHue Go backend. The current app has Home/Saved/Cart
navigation, a live product feed, search, kind filters, product details, and variant selection.
Saved and Cart remain placeholders; texture capture and AR are later epics.

## Run on the web with the Go server

From this directory:

```
flutter build web
```

Then from `../backend`:

```
go run ./cmd/server
```

Open `http://localhost:8080`. The API client uses relative same-origin URLs by default.
On a phone connected to the same private Wi-Fi, run the backend with
`go run ./cmd/server -addr 0.0.0.0:8080` and open `http://<PC-IP>:8080`.

## Run a native Android build

After the Android SDK is configured, connect an Android device and run:

```
flutter run -d <device-id> --dart-define=WALLHUE_API_URL=http://<PC-IP>:8080
```

The override is required on a phone because its `localhost` is not the Windows PC.
Native camera/AR permissions and release network policy are implemented with the AR epics.

## Verify

```
dart format --output=none --set-exit-if-changed lib test
flutter analyze
flutter test
flutter build web
```
