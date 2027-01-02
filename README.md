<p align="center"><img src=".github/hero.svg" alt="Hanzo SDKs" width="880"></p>

# Hanzo AI SDKs

[![Open in Hanzo](https://hanzo.app/badges/open-in-hanzo.svg)](https://hanzo.app/dev/open?repo=github.com/hanzoai/sdk&ref=main&action=open) [![Edit with Hanzo](https://hanzo.app/badges/edit-with-hanzo.svg)](https://hanzo.app/dev/open?repo=github.com/hanzoai/sdk&ref=main&action=edit)

[![Conformance & Spec CI](https://github.com/hanzoai/sdk/actions/workflows/conformance.yml/badge.svg)](https://github.com/hanzoai/sdk/actions/workflows/conformance.yml)
[![OpenAPI 3.1](https://img.shields.io/badge/OpenAPI-3.1-blue.svg)](spec/openapi.json)
[![License](https://img.shields.io/badge/License-Apache--2.0%20%2F%20MIT-green.svg)](LICENSE)
[![Gateway](https://img.shields.io/badge/API-api.hanzo.ai-orange.svg)](https://api.hanzo.ai)

The central repository and conformance specification for all **Hanzo AI SDKs**.

Hanzo provides two distinct, complementary tiers across every major programming language:

1. **Full Cloud SDKs**: Complete, typed projections of the entire Hanzo Cloud platform (over 2,400 operations covering models, agents, compute, storage, datastore, IAM, billing, chain, and networking).
2. **AI & Agents Flagship SDKs**: Ergonomic, hand-crafted libraries tailored specifically for foundation models, streaming inference, agent orchestration, tool calling, memory architectures, MCP (Model Context Protocol), and the **Kai Agent Governance & Behavioral Policy Engine**.
3. **CLI & Developer Utilities**: Unified terminal workflows via [`hanzoai/cli`](https://github.com/hanzoai/cli) and [`hanzo.sh`](https://hanzo.sh).

---

## SDK Matrix

| Language / Platform | Tier | Package | Installation | Repository | Docs |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Python** | Cloud & AI Flagship | `hanzoai` / `hanzo` | `pip install hanzoai` | [hanzoai/python-sdk](https://github.com/hanzoai/python-sdk) | [Python Docs](https://docs.hanzo.ai/docs/sdks/python) |
| **TypeScript / Node** | Cloud & AI Flagship | `hanzoai` / `@hanzo/ai` / `@hanzo/sdk` | `npm i hanzoai` | [hanzoai/js-sdk](https://github.com/hanzoai/js-sdk) · [hanzo-js/sdk](https://github.com/hanzo-js/sdk) | [TypeScript Docs](https://docs.hanzo.ai/docs/sdks/typescript) |
| **Go** | Cloud & AI | `github.com/hanzoai/go-sdk` | `go get github.com/hanzoai/go-sdk` | [hanzo-go/sdk](https://github.com/hanzo-go/sdk) | [Go Docs](https://docs.hanzo.ai/docs/sdks/go) |
| **Rust** | AI & Agents / Cloud | `hanzo-client` / `hanzo` | `cargo add hanzo-client` | [hanzo-rs/sdk](https://github.com/hanzo-rs/sdk) | [Rust Docs](https://docs.rs/hanzo-client) |
| **PHP** | Cloud API | `hanzoai/hanzoai` | `composer require hanzoai/hanzoai` | [hanzo-php/sdk](https://github.com/hanzo-php/sdk) · [hanzoai/php-sdk](https://github.com/hanzoai/php-sdk) | [PHP Docs](https://docs.hanzo.ai/docs/sdks/php) |
| **Ruby** | Cloud API | `hanzoai` | `gem install hanzoai` | [hanzo-ruby/sdk](https://github.com/hanzo-ruby/sdk) · [hanzoai/ruby-sdk](https://github.com/hanzoai/ruby-sdk) | [Ruby Docs](https://docs.hanzo.ai/docs/sdks/ruby) |
| **Dart / Flutter** | Cloud & Mobile | `hanzoai` | `dart pub add hanzoai` | [hanzo-dart/sdk](https://github.com/hanzo-dart/sdk) · [hanzoai/dart-sdk](https://github.com/hanzoai/dart-sdk) | [Dart Docs](https://docs.hanzo.ai/docs/sdks/dart) |
| **Java** | Cloud (typed client) | `ai.hanzo:hanzo-java-cloud` | Gradle / Maven | [hanzo-java/sdk](https://github.com/hanzo-java/sdk) · [hanzoai/java-sdk](https://github.com/hanzoai/java-sdk) | [Java Docs](https://docs.hanzo.ai/docs/sdks/java) |
| **Kotlin** | Cloud & Agents | `ai.hanzo:hanzo-kotlin-cloud` | Gradle / Maven | [hanzo-kotlin/sdk](https://github.com/hanzo-kotlin/sdk) | [Kotlin Docs](https://docs.hanzo.ai/docs/sdks/kotlin) |
| **Swift** | Cloud & Async/Await | `Hanzo` | SwiftPM (tag `v8.0.0`) | [hanzo-swift/sdk](https://github.com/hanzo-swift/sdk) | [Swift Docs](https://docs.hanzo.ai/docs/sdks/swift) |
| **C++** | Native Bindings | `hanzo::hanzo` | CMake `FetchContent` | [hanzo-cpp/sdk](https://github.com/hanzo-cpp/sdk) | [C++ Docs](https://docs.hanzo.ai/docs/sdks/cpp) |
| **C# / .NET** | Cloud (typed client) | `Hanzo` (namespace `Hanzo.AI`) | `dotnet add package Hanzo` | [hanzo-csharp/sdk](https://github.com/hanzo-csharp/sdk) · [hanzoai/csharp-sdk](https://github.com/hanzoai/csharp-sdk) | [C# Docs](https://docs.hanzo.ai/docs/sdks/csharp) |
| **Godot 4** | Game Engine (GDScript & .NET) | `hanzo_ai` (`addons/hanzo_ai`) | Copy `addons/hanzo_ai` | [hanzoai/godot-sdk](https://github.com/hanzoai/godot-sdk) | [Godot Docs](https://github.com/hanzoai/godot-sdk#readme) |
| **Web Fetch** | Browser / Edge | `@hanzo/sdk-fetch` | `npm install @hanzo/sdk-fetch` | [hanzo-js/sdk-fetch](https://github.com/hanzo-js/sdk-fetch) | [Fetch Docs](https://docs.hanzo.ai/docs/sdks/fetch) |
| **Angular** | Frontend Angular | `@hanzo/sdk-angular` | `npm install @hanzo/sdk-angular` | [hanzo-js/sdk-angular](https://github.com/hanzo-js/sdk-angular) | [Angular Docs](https://docs.hanzo.ai/docs/sdks/angular) |
| **Hanzo CLI** | Terminal & Automation | `hanzo` | `curl -fsSL https://hanzo.sh \| sh` | [hanzoai/cli](https://github.com/hanzoai/cli) | [CLI Docs](https://docs.hanzo.ai/docs/cli) |

### Ecosystem Organization Architecture

- **Dedicated Language Orgs**: Each major ecosystem has its own dedicated GitHub organization (`hanzo-php`, `hanzo-ruby`, `hanzo-go`, `hanzo-js`, `hanzo-rs`, `hanzo-py`, `hanzo-swift`, `hanzo-kotlin`, `hanzo-cpp`, `hanzo-dart`). Real code lives in `hanzo-<lang>/sdk`.
- **Public Package Mirrors**: The `hanzoai/*-sdk` repositories under `hanzoai` act as public mirrors and landing redirects.
- **Go Import Resolution**: The Go module import path is `github.com/hanzoai/go-sdk` while the repository sits at `hanzo-go/sdk`. Go modules resolve by module path, not repo URL.
- **PHP Packagist**: The PHP SDK is officially published on Packagist as [`hanzoai/hanzoai`](https://packagist.org/packages/hanzoai/hanzoai) from [`hanzo-php/sdk`](https://github.com/hanzo-php/sdk).
- **RubyGems**: The Ruby SDK is published on RubyGems as [`hanzoai`](https://rubygems.org/gems/hanzoai) from [`hanzo-ruby/sdk`](https://github.com/hanzo-ruby/sdk).
- **Dart Pub**: Published on pub.dev as [`hanzoai`](https://pub.dev/packages/hanzoai) from [`hanzo-dart/sdk`](https://github.com/hanzo-dart/sdk).

---

## Universal API Contract & Configuration

Every official Hanzo SDK speaks the canonical `/v1/<svc>` API surface ([HIP-0119](https://hips.hanzo.ai/hip-0119-hanzo-service-conventions) / [HIP-0128](https://hips.hanzo.ai/hip-0128-resource-surface-standard) — never `/api/*`, zero gRPC, zero sidecars) over **Pure-PQ Native Binary ZAP**, **HTTP/REST**, **WebSocket**, and **SSE**:

### Canonical Transports (`/v1/zap`, `/v1/ws`, `/v1/sse`, `zap://`)

| Transport | Canonical Endpoint / Scheme | Content Type / Security | Use Case |
| :--- | :--- | :--- | :--- |
| **Native Binary ZAP (Direct)** | `zap://<host>.zt` (`:9999`) · `zap:///run/hanzo/hanzod.zap.sock` | Pure-PQ TLS (`ML-KEM-1024` + `ML-DSA-65`), zero-copy binary | Inter-service, node, cloud, storage, and Quasar HA coordination (`:9999`, [HIP-1482](https://hips.hanzo.ai/hip-1482-quasar-infrastructure-ha-fencing-and-poai-compute-receipts)) |
| **ZAP over WebTransport / HTTP/2** | `POST https://api.hanzo.ai/v1/zap` · `https://zap.hanzo.ai/v1/zap` | `application/x-zap`, `ZPT1` stateless session tickets (`Method.TICKET`) | Primary full-duplex and unary zero-JSON RPC for Web, Desktop, CLI, and SDKs |
| **Binary WebSocket Duplex** | `wss://api.hanzo.ai/v1/ws` | Binary ZAP frames (`ZPT1` ticket or IAM bearer) | Universal duplex fallback for browsers and NAT-traversed clients |
| **HTTP/2 SSE Stream** | `GET https://api.hanzo.ai/v1/sse?topic=...` | `text/event-stream` | Cursor-resumable event streams and external SSE compatibility |
| **Canonical REST / OpenAI Compat** | `https://api.hanzo.ai/v1/<svc>` | `application/json` | Generated `/v1` operations, OpenAI/Anthropic compatibility adapters |

All Hanzo services are 100% zero-gRPC and zero-sidecar: infrastructure coordination (`hanzoai/ha` Quasar), durable tasks (`/v1/tasks`), observability (`/v1/o11y`), and object storage (`s3-archive` 8 TB tier) run natively over `/v1/<svc>` and Pure-PQ binary ZAP, with verifiable `ML-DSA-65` compute receipts settling to **Hanzo Network L1 (chain ID `36963`)**.

### Environment Variables

| Variable | Default Value | Description |
| :--- | :--- | :--- |
| `HANZO_API_KEY` | *(Required)* | Secret API key (`sk-...`) or frontend publishable key (`pk-...`). |
| `HANZO_BASE_URL` | `https://api.hanzo.ai/v1` | Root API gateway endpoint. |
| `HANZO_ORG_ID` | `None` | Optional tenant / organization identifier (`X-Hanzo-Org` header). |
| `HANZO_MODEL` | `zen6` | Default frontier model ID. |
| `HANZO_TIMEOUT` | `60` | HTTP request timeout in seconds. |
| `HANZO_MAX_RETRIES`| `3` | Maximum retry attempts for 429/5xx status codes with exponential backoff. |

### Model Catalog (Zero Credential Route)

The model catalog is identical for all callers and requires no authentication token:

```bash
curl https://catalog.hanzo.ai/v1/models
# or
curl https://api.hanzo.ai/v1/models
```

Recommended frontier models:
- **`zen6`**: Latest Zen model, the default open-weights generation family.
- **`zen6-coder`**: Specialized high-efficiency coding and architecture model.
- **`enso`**: Lightweight, ultra-low latency model for high-frequency agent actions.
- **`zen-embed`**: 1536-dimensional dense vector embeddings.

### Kai Agent Governance & Decision API

Kai provides explicit policy evaluation and behavioral consistency benchmarking for autonomous agents:

```http
POST /v1/decisions
Content-Type: application/json
Authorization: Bearer sk-...

{
  "agent_id": "agent-support-01",
  "policy_id": "pol-financial-safety-v2",
  "action": {
    "type": "execute_transaction",
    "payload": { "amount": 25.00, "currency": "USD" }
  },
  "context": { "user_authenticated": true }
}
```

Verdict replies: `ALLOW`, `DENY`, or `MODIFY` with deterministic confidence scores and reasoning audits.

---

## Hanzo Zoo in Go

The Go module in `go/` exposes `client.Zoo` for the research catalog and Science Ledger projections at `/v1/zoo`. The fleet and private views require Hanzo IAM authorization in the active organization.

```go
import (
    "context"

    "github.com/hanzoai/sdk/go"
)

func fleet(ctx context.Context, client *hanzo.Client) (*hanzo.ZooIndexResponse, error) {
    yes := true
    return client.Zoo.Fleet(ctx, &hanzo.ZooIndexOpts{IncludePrivate: &yes, History: &yes})
}
```

Use `Runs` with `ZooRunsOpts`, or `Experiments`, `Evaluations` and `Benchmarks` with `ZooIndexOpts`. The latter accepts `View: "pareto"` and `Axis: "latency"` for a latency comparison.

### Review a release

`PublicationEligibility` reads the current paired release digest through Hanzo IAM. Review the matching evidence and pass that exact digest to `Publish`. The SDK rechecks approval and compares the acknowledgement with your decision. If it differs, read the model before retrying. An empty list clears claims, false hides receipts, and omitted fields retain their values on the same release. `Retract` works even if approval has expired.

### Zoo events

Use `Stream` for application SSE at `/v1/zoo/stream`. Native clients can replay missed notifications with `SubscribeReplay` over binary `/v1/zap` or subscribe with `StreamZAP` over `/v1/ws`. Resume a native subscription from the last processed sequence on the same subject. A publication notice tells clients to refresh the affected view. Read details through Zoo with the current IAM scope.

### Interpreting a record

Read `sources`, `observed_at`, `history_truncated` and `next_cursor` before counting work. An unavailable source leaves activity unknown. A Science record marked `unverified_running` needs a fresh Compute observation. `historical_import` records describe past work.

On a job, `target` is a requested placement and `claimed_worker` is the scheduler's binding. In Science attribution, `agent_host` identifies the reported research workstation. `agent_model` and `agent_model_revision` identify the software agent's model, while `model` identifies the research subject. Treat declarations as unverified and skip conflicting attributions. An absent `autonomous` field means unknown.

Use the same filters with each returned cursor. Benchmarks support `compare`, `leaderboard` and `pareto` views. Match `track`, `cohort` and `checkpoint_sha256` before comparing scores. Use `receipt_sha256` and `baseline_run` to trace a reported change. A telemetry measurement belongs to its own `run_id`, `track` and `measured_at`.

From `go/`, run `go run ./cmd/qualify-zoo` to check anonymous reads, private denials, the event stream and service health. Use `-base` to test an independent Cloud installation.

## Conformance Specification & Test Harness

This repository holds the canonical OpenAPI 3.1 specification and automated test fixtures to ensure 100% cross-language behavioral compatibility:

- **`spec/openapi.json`**: Official OpenAPI 3.1 specification for `/v1`.
- **`conformance/fixtures/`**: Wire test vectors for authentication headers, native binary ZAP transport (`zap_transport.json`), unary chat completions, SSE streaming events, tool calling, embeddings, Kai decisions, and error envelopes.
- **`conformance/runner.py`**: Self-contained Python test harness and local mock server.

### Running the Conformance Suite Locally

```bash
# Validate all fixtures, OpenAPI schema, and run wire tests against the mock gateway
python3 conformance/runner.py --validate-all

# Spin up a standalone local mock gateway on port 8080 for testing any language SDK
python3 conformance/runner.py --server --port 8080
```

---

## Quickstart Examples

### Python

```python
from hanzoai import Hanzo

client = Hanzo()

# Chat Completion
response = client.chat.completions.create(
    model="zen6",
    messages=[{"role": "user", "content": "Hello Hanzo!"}]
)
print(response.choices[0].message.content)
```

### TypeScript / JavaScript

```typescript
import { Hanzo } from '@hanzo/ai';

const client = new Hanzo();

const response = await client.chat.completions.create({
  model: 'zen6',
  messages: [{ role: 'user', content: 'Hello Hanzo!' }],
});
console.log(response.choices[0].message.content);
```

### Go

```go
package main

import (
    "context"
    "fmt"
    "github.com/hanzoai/go-sdk"
)

func main() {
    client := hanzo.NewClient()
    resp, _ := client.Chat.CreateCompletion(context.Background(), hanzo.ChatCompletionRequest{
        Model: "zen6",
        Messages: []hanzo.ChatMessage{{Role: "user", Content: "Hello from Go!"}},
    })
    fmt.Println(resp.Choices[0].Message.Content)
}
```

### PHP

```php
<?php
require_once __DIR__ . '/vendor/autoload.php';

use Hanzo\Client;

$client = new Client();
$reply = $client->chat->completions->create([
    'model' => 'zen6',
    'messages' => [['role' => 'user', 'content' => 'Hello from PHP!']]
]);
echo $reply['choices'][0]['message']['content'] . "\n";
```

### Ruby

```ruby
require 'hanzoai'

client = Hanzoai::Client.new
reply = client.chat.completions.create(
  model: 'zen6',
  messages: [{ role: 'user', content: 'Hello from Ruby!' }]
)
puts reply.choices.first.message.content
```

### Rust

```rust
use hanzo_client::{Client, ChatMessage, Role};

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    let client = Client::from_env();
    let reply = client.chat().create_completion("zen6", vec![
        ChatMessage { role: Role::User, content: "Hello from Rust!".into() }
    ]).await?;
    println!("{}", reply.choices[0].message.content);
    Ok(())
}
```

*(See [`examples/`](examples/) for complete standalone scripts in Go, Rust, Python, PHP, Ruby, Dart, and cURL).*

---

## Documentation & Resources

- [Official Documentation](https://docs.hanzo.ai/docs/sdks)
- [API Reference](https://api.hanzo.ai)
- [API Key Management](https://hanzo.ai/account/keys)
- [Kai Decision Engine & Behavioral Governance](https://docs.hanzo.ai/docs/kai)

---

## Company & Support

Hanzo AI is led by CEO **Antje Worring** and CTO **Zach Kelling**.

- **Location**: San Francisco, CA
- **Inquiries & Support**: [dev@hanzo.ai](mailto:dev@hanzo.ai) · [support@hanzo.ai](mailto:support@hanzo.ai)

---

## License

Licensed under the [Apache License, Version 2.0](LICENSE) or the [MIT License](LICENSE) at your option.
