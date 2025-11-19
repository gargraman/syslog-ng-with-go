# Log Parsing Service

A high-performance log parsing service with CGO-integrated native C library bindings for pattern matching.

## Architecture

- **Multi-stage Pipeline**: Raw → Parse → Decorate → Transform → Output
- **CGO Integration**: Native C library for pattern matching
- **Worker Pool**: Concurrent processing with configurable workers
- **Pattern Database**: Hot-reloadable pattern databases
- **Multi-tenant**: Per-customer pattern database support

## Building

```bash
make build
```

## Running

```bash
make run
```

Or directly:
```bash
./bin/parserd -config config.yaml
```

## Configuration

Edit `config.yaml` to configure:
- Number of workers
- Batch size
- Input/output paths
- Pattern database locations

## Input Format

Place JSON log files in the `input/` directory. Each file should contain an array of log messages:

```json
[
  {
    "rawsrchostname": "server1.example.com",
    "rawmsg": "sshd[12345]: authentication failure",
    "program": "sshd",
    "meta_ts": 1700000000,
    "_eventid": "evt-001",
    "customer_id": "customer1"
  }
]
```

## Output

Processed logs are written to:
- `output/matched/` - Successfully parsed events
- `output/unmatched/` - Events that didn't match any pattern
- `output/errors/` - Events with parsing errors
- `output/summary.json` - Processing statistics

## Pattern Databases

Pattern databases are in XML format (syslog-ng compatible):
- `patterns/default/patterns.xml` - Default patterns
- `patterns/customers/{customer_id}/patterns.xml` - Customer-specific patterns

## Performance

- Configurable GC tuning for high throughput
- Memory pooling for efficient allocation
- Pre-allocated worker result arrays
- Minimal CGO overhead

## Testing

```bash
make test
```
