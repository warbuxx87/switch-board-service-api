# Switchboard Service API

> Go client library and Swagger spec for the Switchboard Service: exchange and trade-pair lookup, service-key validation.

<p>
<img src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
<img src="https://img.shields.io/badge/Swagger-85EA2D?style=flat-square&logo=swagger&logoColor=black" alt="Swagger" />
</p>

A shared Go package that other services import to talk to the [Switchboard Service](https://github.com/warbuxx87/switch-board-service): requesting exchange info, listing allowed trade pairs and validating service keys. The documented API contract lives in `docs/swagger`.

## Where it fits

Part of Alkemi's distributed market-data platform: a set of Go microservices that collect completed trades from exchange containers, relay them to oracles and a VWAP price index, and settle results on-chain.

```mermaid
flowchart LR
	EX[Exchange containers] -->|completed trades| DR[Data Relay Service]
	SB[Switchboard Service] -. whitelist + service keys .-> DR
	SB -. service keys .-> PI
	DS[Discovery Service] -. relay registry .-> OR
	DR -->|REST / WebSocket| PI[Price Index Service<br/>VWAP]
	DR -->|REST / WebSocket| OR[Oracles / Book-keeper nodes]
	OR -->|settlement votes| SC[(Settlement contract)]
	ADM[Switchboard Dashboard] --> SB
```

## How it works

- `switch-board-service-api.go` holds the typed request and response structs and client calls, including `RequestExchangeInfo` and `ValidateAccess`.
- The docs are published automatically through a CI pipeline.

## Stack

Go, Swagger

## Running locally

```bash
go get <module>   # import as a library
```

## Credits

Built at Alkemi by Raynaldo Rivera, Lekan Adigun and me (2019–2020).

---
<sub>Part of <a href="https://github.com/warbuxx87">Ryan Breen's</a> work · <a href="https://www.linkedin.com/in/breen-ryan/">LinkedIn</a></sub>
