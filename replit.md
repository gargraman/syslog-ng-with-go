# Overview

This is a high-performance log parsing service written in Go that processes log messages through a multi-stage pipeline. The application integrates native C libraries via CGO for pattern matching capabilities, providing a production-ready system for parsing, enriching, and transforming log data at scale. The service supports multi-tenant deployments with per-customer pattern databases and uses concurrent worker pools for optimal throughput.

# User Preferences

Preferred communication style: Simple, everyday language.

# System Architecture

## Core Processing Pipeline

The application implements a multi-stage pipeline architecture:
- **Raw Logs → Parse → Decorate → Transform → Output**

This design separates concerns and allows each stage to be independently optimized. The parse stage extracts structured fields from raw messages, the decoration stage enriches events with metadata, and the transform stage prepares data for output.

**Rationale**: Multi-stage pipelines provide modularity, making it easier to test, debug, and extend individual stages without affecting the entire system.

## CGO Integration Layer

The service integrates native C libraries for pattern matching through CGO:
- **C Library Bindings**: Wraps syslog-ng and eventlog C libraries for high-performance pattern matching
- **Memory Bridge**: Manages memory allocation between Go and C contexts
- **Callback Mechanisms**: Implements bidirectional communication between Go and C code
- **Thread Safety**: Ensures safe concurrent access across multiple worker threads

**Rationale**: CGO integration enables leveraging existing high-performance C libraries (syslog-ng pattern matching) while maintaining Go's concurrency and safety features. This hybrid approach provides optimal performance for computationally intensive parsing operations.

**Trade-offs**: CGO introduces complexity in build processes and cross-language memory management, but the performance gains for pattern matching justify this overhead.

## Concurrency Model

The application uses a worker pool pattern for concurrent processing:
- **Configurable Worker Count**: Number of parallel workers can be tuned via configuration
- **Batch Processing**: Events are processed in batches to reduce overhead
- **Channel-based Communication**: Go channels coordinate work distribution

**Rationale**: Worker pools provide controlled concurrency, preventing resource exhaustion while maximizing CPU utilization. Batch processing reduces per-event overhead and improves cache locality.

## Data Models

### RawMessage Structure
Represents incoming log entries with fields including:
- Source hostname, IP address, port
- Raw message content and program name
- Timestamps and event identifiers
- Customer ID for multi-tenant support

### Processed Event Structure
Contains:
- Original raw data
- Extracted metadata fields
- Match status and error information

**Rationale**: Separating raw and processed data preserves original information for debugging while adding structured metadata for downstream consumers.

## Pattern Database System

The service supports:
- **Default Pattern Database**: Shared pattern matching rules
- **Customer-Specific Databases**: Per-tenant customization via customer_id
- **Hot Reloading**: Pattern databases can be reloaded without service restart
- **File-based Storage**: Pattern databases stored in configurable file paths

**Rationale**: Multi-tenant pattern support allows serving multiple customers with different parsing needs from a single service instance. Hot reloading enables updates without downtime.

## Input/Output Architecture

### Input Processing
- **File-based Input**: JSON log files placed in `input/` directory
- **Array Format**: Each file contains an array of log message objects
- **Asynchronous Reading**: Input files processed independently

### Output Generation
- **Matched Events**: Successful parses written to `output/matched/`
- **Summary Statistics**: Aggregate metrics in `output/summary.json`
- **Structured JSON**: All output in JSON format for easy integration

**Rationale**: File-based I/O simplifies deployment and testing. JSON format ensures compatibility with standard log processing tools.

## Configuration Management

YAML-based configuration (`config.yaml`) controls:
- Worker pool size
- Batch size
- Input/output directory paths
- Pattern database locations

**Rationale**: External configuration allows tuning for different environments without code changes.

## Build System

Makefile-based build process:
- **Make Build**: Compiles the service with CGO support
- **Make Run**: Executes the compiled binary
- **Binary Output**: `bin/parserd` executable

**Rationale**: Makefile provides a standardized build interface and handles CGO compilation complexity.

# External Dependencies

## Native C Libraries

### syslog-ng
- **Purpose**: Pattern matching engine for log parsing
- **Version**: Based on syslog-ng-4.10.2
- **Integration**: Via CGO bindings
- **Source**: https://github.com/syslog-ng/syslog-ng

### eventlog
- **Purpose**: Structured event logging framework
- **Integration**: Via CGO bindings
- **Source**: https://github.com/balabit/eventlog

**Note**: These C libraries are embedded and integrated through CGO, requiring C compiler toolchain for builds.

## Go Runtime Dependencies

- **CGO**: Required for C library integration
- **Standard Library**: Uses encoding/json for I/O, sync primitives for concurrency

## File System Dependencies

- **Input Directory**: `input/` for incoming log files
- **Output Directory**: `output/` for processed results
- **Pattern Databases**: File-based storage for matching rules (paths configurable)

## Build Dependencies

- **C Compiler**: Required for CGO compilation (gcc/clang)
- **Make**: Build orchestration tool