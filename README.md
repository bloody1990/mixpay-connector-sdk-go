# mixpay-connector-sdk-go

**Abstractions only** for exchange connectors — implementations stay in `mixpay-exchange-*` repos.

## layout

| package | purpose |
|---------|---------|
| `connector/` | `ExchangeConnector`, `UpstreamClient` interfaces |
| `binance/` | Binance `Service` wrapping `UpstreamClient` |
| `middleware/` | shared auth, otel, prometheus (uses go-telemetry) |

## pattern

```
HTTP handler (exchange-binance/cmd)
    → connector.ExchangeConnector (sdk)
        → UpstreamClient (mixpay-exchange-binance/internal/upstream)
            → Binance SAPI HTTP
```

payments-api never imports this SDK — internal REST only.

## observability

Import `github.com/mixpay/go-telemetry` for spans/metrics — not raw otel in handlers.
