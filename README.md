# MeetPipe

Движок [olcRTC](https://github.com/ghostlane-project/olcrtc) — WebRTC-ретранслятор для браузерных созвонов (Mamba/Jitsi, VK Calls, SaluteJazz). Это форк под инфраструктуру LaneDeck.

## Ветки

- `main` — актуальная линия (база `proofkit`)
- `proofkit` — основная ветка разработки форка
- `server-performance` — работа над производительностью сервера

## Релизы

Тег `v*` запускает `.github/workflows/release.yml`, который собирает и выкладывает в релиз:

| Артефакт | Что это |
| --- | --- |
| `olcrtc-linux-amd64`, `olcrtc-linux-arm64` | сервер бинарник `./cmd/olcrtc` (CGO off, trimpath) |
| `Xray-linux-64.zip`, `Xray-linux-arm64-v8a.zip` | официальный Xray релиза (с проверкой SHA по `.dgst`) |
| `SHA256SUMS.txt` | суммы всех артефактов |

Из релизов MeetPipe установщик [LaneDeck](https://github.com/huKM565/LaneDeck) скачивает olcRTC и Xray (`https://github.com/huKM565/MeetPipe/releases/latest/download/...`) и сверяет по `SHA256SUMS.txt`.

## Сборка вручную

```
go build -trimpath -ldflags "-s -w" ./cmd/olcrtc
```

Требования: Go 1.26+, Linux.
