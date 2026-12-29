# Boq actor remodel

**Status: design, not implemented.** Anything marked *today* describes the current code. Everything else is the target.

A Boq app becomes a system of actors. Each actor is an isolated VM with its own state and a mailbox. Actors run in parallel and talk only by sending messages through a message bus. The compiler, bytecode, and VM stay, and gain the pieces needed to describe and run that system.

## Contents

- [Goals](#goals)
- [What comes from Erlang](#what-comes-from-erlang)
- [Language model](#language-model)
- [Architecture](#architecture)
- [Object models](#object-models)
- [Actor lifecycle](#actor-lifecycle)
- [Runtime sequences](#runtime-sequences)
- [Method policies](#method-policies)
- [Failure and supervision](#failure-and-supervision)
- [Ingestion: source to bytecode](#ingestion-source-to-bytecode)
- [VM changes](#vm-changes)
- [Host API and boqc](#host-api-and-boqc)
- [Rules](#rules)
- [Migration](#migration)
- [Order of work](#order-of-work)
- [Open questions](#open-questions)

## Goals

1. An app declares actor types and the instances that start with the program. Code can spawn more instances while it runs.
2. Every actor starts from the same shared state, declared at the top level of `app.boq`. Each actor owns its own copy.
3. One declared instance is `main` and receives the program's arguments.
4. Each actor has its own VM. Actors run in parallel, and a single actor handles its messages in order.
5. Actors communicate only through messages carried by a message bus.
6. Methods declare whether they only read state, so reads can run in parallel, and how a message is delivered when the actor is busy.
7. Failures are isolated to one actor and handled by a supervisor.
8. Plain scripts, libraries, the REPL, and the evaluator keep working as they do today.

## What comes from Erlang

| Erlang | Boq |
|--------|-----|
| Process | Actor instance, backed by one VM |
| Pid | Actor reference |
| Registered name | Declared `instance` |
| `spawn` | `spawn` |
| Mailbox | Mailbox owned by the message bus |
| `gen_server:cast` | `send` |
| `gen_server:call` | `ask` |
| Messages copied between heaps | Message data copied on send |
| `link`, `monitor` | `actors.link`, `actors.monitor` |
| Supervisor, `one_for_one` | Root supervisor |
| Application callback module | `app.boq` and its `main` instance |

Boq differs from Erlang in three ways. Actor state is mutable variables inside one VM. Messages name a method instead of being matched against patterns. Methods carry read and delivery policies that the bus enforces.

## Language model

### A complete app

```boq
app "service";
version "0.1.0";
author "Boq";

use("fs");

// Shared start state. Every actor gets its own copy.
let hits = 0;
const greeting = "hello";
let format = func(name) { return greeting + ", " + name; };

actor Counter(initial) {
  let total = initial;

  on add(n) {
    total = total + n;
    hits = hits + 1;
    return total;
  };

  read on get() {
    return total;
  };

  wait on reset() {
    total = 0;
  };

  reject on ping() {
    return "pong";
  };
};

actor Worker {
  on run(replyTo, name) {
    send replyTo.done(format(name));
  };
};

actor Driver {
  let pending = 0;

  on start(args) {
    send counter.add(1);
    print(ask counter.get());

    for (let i = 0; i < len(args); i++) {
      let worker = spawn Worker();
      pending = pending + 1;
      send worker.run(self, args[i]);
    }
  };

  on done(text) {
    print(text);
    pending = pending - 1;
  };
};

instance counter = Counter(0);
instance driver = Driver();
main driver;
```

### Top level of `app.boq`

| Allowed | Compile error |
|---------|---------------|
| `app`, `version`, `author` | A bare expression or call, such as `print(1);` |
| `import`, `use`, `extern` | `if`, `for`, `return` |
| `let`, `const` with a pure initializer | Assignment |
| `actor`, `instance`, `main` | `export` |

`export` is not used at the top of `app.boq`. Outside callers reach an app through its declared instances and their methods.

### Shared start state

Top-level `let` and `const` declarations are a template. Every actor VM runs them when it starts, so each actor begins with the same values in its own memory. When `counter` increments `hits`, no other actor sees that change.

Because these initializers run once per actor, they must be pure. A pure initializer may use literals, arrays, hashes, function literals, operators, earlier shared names, and calls to functions the compiler proves pure. It may not call `print`, a host function, `spawn`, `send`, or `ask`. Files and libraries imported by an app follow the same rule for their top level.

### Actor types

```boq
actor Name(params) {
  let state = params;
  const limit = 10;
  let helper = func() { return state; };

  on method(arg) { ... };
};
```

- An actor type is declared only at the top level of `app.boq`.
- Its body holds `let`, `const`, and methods. Parameters are available to the body's initializers.
- State declared in the body is private to instances of that type.
- Inside a method, `self` is the current actor's reference.
- A method may call another method of the same actor directly with `method(arg)`. That is an ordinary function call on the same VM.
- Actor types are visible throughout `app.boq`, regardless of declaration order.

### Instances and `main`

- `instance name = Type(args);` declares a named actor that starts with the program. The name is a reference visible in every actor.
- Instance arguments must be pure and may only use shared names.
- `main name;` selects one declared instance. That instance's type must define `on start(args)` or `on start()`. `args` is an array of strings.
- `main` is optional. An app without one can still be hosted from Go. Running it with `boqc` is an error.

### Spawning

`spawn Type(args)` creates a new instance and returns its reference. The new actor is fully initialized before `spawn` returns. A spawned actor has no name.

### Messages

| Form | Behavior | Result |
|------|----------|--------|
| `send ref.method(args)` | Hands the message to the bus and continues | `null` |
| `ask ref.method(args)` | Hands the message to the bus and waits for the method's return value | The return value |

`send` and `ask` take a member call. A plain `ref.method(args)` is a runtime error, because a reference has no members. When the receiver is a declared instance or a variable bound directly from `spawn`, the compiler checks the method name and argument count. Otherwise the bus checks them at delivery.

### Method modifiers

```boq
on write(x) { ... };            // mutating, queue
read on view() { ... };         // read-only, queue
wait on commit() { ... };       // mutating, wait
reject on probe() { ... };      // mutating, reject
read reject on peek() { ... };  // read-only, reject
```

`read` marks a method as read-only. `queue`, `wait`, and `reject` choose the delivery policy, and `queue` is the default. See [Method policies](#method-policies).

### Actor control module

Inside `app.boq`, the runtime provides an `actors` module without a `use` statement. Each VM gets its own copy of the module, bound to that actor.

| Member | Effect |
|--------|--------|
| `actors.link(ref)` | Link the current actor with `ref` |
| `actors.unlink(ref)` | Remove that link |
| `actors.monitor(ref)` | Ask to be told when `ref` stops |
| `actors.stop(ref)` | Stop `ref` after its current message |
| `actors.alive(ref)` | Whether `ref` is running |
| `actors.trySend(ref, "method", args)` | Like `send`, returning `true` if accepted and `false` if refused |
| `actors.tryAsk(ref, "method", args, timeoutMs)` | Like `ask`, returning `{"ok": bool, "value": ..., "error": ...}` |

Boq has no exception handling, so a refused or timed-out `send` or `ask` crashes the caller. `trySend` and `tryAsk` let a caller handle those outcomes.

### Contextual keywords

`actor`, `instance`, `main`, `on`, `read`, `queue`, `wait`, `reject`, `send`, `ask`, and `spawn` stay ordinary identifiers in the lexer. The parser treats one as a keyword only when it is followed by another identifier:

| Position | Pattern |
|----------|---------|
| Statement | `actor Name`, `instance name`, `main name` |
| Actor body | `on name(`, or modifiers followed by `on name(` |
| Expression | `send expr`, `ask expr`, `spawn Type(` |

`let send = 1;` and `main.run()` keep their current meaning. `self` is a binding that exists only inside actor bodies.

## Architecture

```mermaid
flowchart TB
  subgraph Host["Host"]
    boqc["boqc"]
    goHost["Go host"]
  end

  subgraph ProgramLayer["Program layer"]
    program["Program"]
    build["Build and cache"]
  end

  subgraph ActorLayer["Actor runtime"]
    system["System"]
    supervisor["Supervisor"]
    bus["Message bus"]
    actorA["Actor driver"]
    actorB["Actor counter"]
  end

  subgraph HAL["HAL"]
    modules["use modules"]
    externs["extern values"]
  end

  subgraph Machine["Machine"]
    compiler["Compiler"]
    bytecode["Bytecode"]
    vm["VM"]
  end

  boqc --> program
  goHost --> program
  program --> build
  build --> compiler
  compiler --> bytecode
  program --> system
  system --> supervisor
  system --> bus
  supervisor --> actorA
  supervisor --> actorB
  bus <--> actorA
  bus <--> actorB
  actorA --> vm
  actorB --> vm
  bytecode --> vm
  vm --> HAL
```

| Layer | Owns | Does not know |
|-------|------|---------------|
| Host | Flags, process exit, Go code | VM internals |
| Program | Input selection, build cache, starting a system | Mailboxes and scheduling |
| Actor runtime | Actors, mailboxes, delivery, supervision, shutdown | Opcode semantics |
| HAL | Native modules and externs | Actors |
| Machine | Compilation, bytecode, execution | What `main` or a delivery policy means |

The VM sees the bus only through an interface. It forwards `spawn`, `send`, and `ask` to that interface and pushes whatever comes back.

## Object models

### Runtime

```mermaid
classDiagram
  class Program {
    +bytecode Bytecode
    +externs map
    +modules map
    +Compile() error
    +Run(args) error
    +Start() System
  }
  class System {
    +spec ActorSystem
    +bus Bus
    +supervisor Supervisor
    +output Writer
    +Actor(name) Ref
    +Spawn(type, args) Ref
    +Send(ref, method, args) error
    +Ask(ctx, ref, method, args) Value
    +Wait() error
    +Close() error
  }
  class Supervisor {
    +strategy one_for_one
    +maxRestarts int
    +window duration
    +children map
    +Crashed(actor, err)
  }
  class Actor {
    +id ActorID
    +name string
    +type ActorType
    +state ActorState
    +vm VM
    +readers list
    +lock RWMutex
    +links set
    +monitors list
    +loop()
    +dispatch(msg)
  }
  class VM {
    +globals slice
    +stack slice
    +frames slice
    +bus BusPort
    +Run() error
    +Call(fn, args) Object
  }
  class BusPort {
    <<interface>>
    +Spawn(type, args) Ref
    +Send(ref, method, args) error
    +Ask(ref, method, args) Object
    +Instance(index) Ref
    +Self() Ref
  }

  Program --> System : starts
  System *-- Supervisor
  System *-- Bus
  Supervisor o-- Actor : supervises
  Actor *-- VM : primary
  Actor o-- VM : readers
  VM --> BusPort
  BusPort ..> Bus : bound to one actor
```

### Message bus

```mermaid
classDiagram
  class Bus {
    +registry Registry
    +waits WaitGraph
    +timeout duration
    +Deliver(from, msg) error
    +Reply(msg, result)
  }
  class Registry {
    +byID map
    +byName map
    +Lookup(ref) Actor
  }
  class Mailbox {
    +queue list
    +capacity int
    +Push(msg) error
    +Pop() Message
    +TakeReads(limit) list
  }
  class Message {
    +id uint64
    +from ActorID
    +to Ref
    +method string
    +args list
    +policy Delivery
    +readOnly bool
    +reply chan
  }
  class Ref {
    +id ActorID
    +name string
  }
  class WaitGraph {
    +edges map
    +Enter(from, to) error
    +Leave(from)
  }

  Bus *-- Registry
  Bus *-- WaitGraph
  Bus *-- Mailbox : one per actor
  Mailbox o-- Message
  Message --> Ref
```

A `Ref` to a declared instance carries its name, and the registry resolves that name to the current incarnation. A `Ref` to a spawned actor carries only its id.

### Bytecode

```mermaid
classDiagram
  class Bytecode {
    +Instructions
    +Constants
    +NumLocals int
    +Pages
    +Externs
    +Modules
    +Exports
    +Kind string
    +Name string
    +Version string
    +Author string
    +Actors ActorSystem
  }
  class ActorSystem {
    +SharedGlobals int
    +Types list
    +Instances list
    +Main int
  }
  class ActorType {
    +Name string
    +Init int
    +NumGlobals int
    +Methods list
  }
  class Method {
    +Name string
    +Func int
    +Arity int
    +ReadOnly bool
    +Delivery Delivery
  }
  class Instance {
    +Name string
    +Type int
    +Args int
  }

  Bytecode *-- ActorSystem
  ActorSystem *-- ActorType
  ActorSystem *-- Instance
  ActorType *-- Method
  Instance --> ActorType : Type index
```

`Init`, `Func`, and `Args` are indexes of `CompiledFunction`s in the shared constant pool. `Main` is an index into `Instances`, or `-1`.

## Actor lifecycle

```mermaid
stateDiagram-v2
  [*] --> Initializing: instance or spawn
  Initializing --> Idle: init finished
  Initializing --> Crashed: init error
  Idle --> Running: next message
  Running --> Idle: message done, mailbox empty
  Running --> Running: message done, more queued
  Running --> Waiting: ask or wait delivery
  Waiting --> Running: reply or accepted
  Waiting --> Crashed: timeout or deadlock
  Running --> Crashed: error
  Idle --> Stopped: stop or shutdown
  Running --> Stopped: stop requested
  Crashed --> [*]
  Stopped --> [*]
```

A restart creates a new `Actor` with a new id. For a declared instance, the registry points the same name at the new actor.

## Runtime sequences

### Startup

```mermaid
sequenceDiagram
  actor User
  participant boqc
  participant Program
  participant System
  participant Bus
  participant Driver as driver
  participant Counter as counter

  User->>boqc: boqc appdir -- ada
  boqc->>Program: Dir(appdir), Stdlib(), Run("ada")
  Program->>Program: compile or reuse cache
  Program->>System: new System(bytecode)
  System->>Bus: register instance names
  par initialize declared instances
    System->>Driver: shared init, then Driver init
  and
    System->>Counter: shared init, then Counter init
  end
  Driver-->>System: idle
  Counter-->>System: idle
  System->>Bus: send driver.start(["ada"])
  Bus->>Driver: start
  System->>System: wait for quiescence
  System-->>Program: nil or error
  Program-->>boqc: nil or error
  boqc-->>User: exit 0 or 1
```

All declared instances are registered before any of them initializes, so an initializer can hold a reference to another instance. No message is dispatched until every declared instance is idle. If any declared instance fails to initialize, startup fails.

### Spawn

```mermaid
sequenceDiagram
  participant Parent as driver
  participant Bus
  participant System
  participant Child as new Worker

  Parent->>Bus: spawn Worker()
  Bus->>System: create Worker
  System->>Child: new VM
  Child->>Child: shared init, then Worker init
  Child-->>System: idle
  System->>Bus: register id
  Bus-->>Parent: Ref
  Note over Child: runs on its own goroutine
```

The parent waits while the child initializes. An init error in the child is returned to the parent and crashes the parent.

### Send

```mermaid
sequenceDiagram
  participant Driver as driver
  participant Bus
  participant Mailbox
  participant Counter as counter

  Driver->>Bus: send counter.add(1)
  Bus->>Bus: resolve ref, check method and arity, copy args
  Bus->>Mailbox: push message
  Bus-->>Driver: null
  Mailbox->>Counter: pop
  Counter->>Counter: vm.Call(add, 1)
  Note over Counter: result discarded
```

### Ask

```mermaid
sequenceDiagram
  participant Driver as driver
  participant Bus
  participant Counter as counter

  Driver->>Bus: ask counter.get()
  Bus->>Bus: record wait edge driver to counter
  Bus->>Counter: enqueue with reply channel
  Counter->>Counter: vm.Call(get)
  Counter->>Bus: reply 1
  Bus->>Bus: clear wait edge, copy result
  Bus-->>Driver: 1
```

If the reply does not arrive within the timeout, or the target crashes first, `ask` fails and the caller crashes. The default timeout is 5 seconds and the host can change it.

### Delivery policies

```mermaid
sequenceDiagram
  participant Sender
  participant Bus
  participant Target

  Note over Target: busy with another message
  Sender->>Bus: send target.queued()
  Bus->>Bus: append to mailbox
  Bus-->>Sender: null

  Sender->>Bus: send target.waited()
  Bus->>Bus: hold sender
  Target->>Bus: ready for next message
  Bus->>Target: start waited
  Bus-->>Sender: null

  Sender->>Bus: send target.rejected()
  Bus-->>Sender: busy error
```

### Parallel reads

```mermaid
sequenceDiagram
  participant Mailbox
  participant Dispatcher as actor dispatcher
  participant VM1 as primary VM
  participant VM2 as reader VM

  Dispatcher->>Mailbox: take consecutive read messages
  Mailbox-->>Dispatcher: get, get
  Dispatcher->>Dispatcher: take read lock
  par
    Dispatcher->>VM1: Call(get)
  and
    Dispatcher->>VM2: Call(get)
  end
  VM1-->>Dispatcher: result
  VM2-->>Dispatcher: result
  Dispatcher->>Dispatcher: release read lock
  Dispatcher->>Mailbox: next message is a write
  Dispatcher->>VM1: Call(add) alone
```

### Crash and restart

```mermaid
sequenceDiagram
  participant Counter as counter
  participant Bus
  participant Supervisor
  participant New as new counter
  participant Watcher as monitoring actor

  Counter->>Counter: error in add
  Counter->>Bus: crash
  Bus->>Bus: drop queued messages, fail pending asks
  Bus->>Watcher: down(counter, reason)
  Bus->>Supervisor: Crashed(counter)
  Supervisor->>Supervisor: check restart limit
  Supervisor->>New: initialize from the same instance args
  New-->>Supervisor: idle
  Supervisor->>Bus: point name counter at new actor
```

### Deadlock detection

```mermaid
sequenceDiagram
  participant A
  participant Bus
  participant B

  A->>Bus: ask B.f()
  Bus->>Bus: wait edge A to B
  B->>Bus: ask A.g()
  Bus->>Bus: edge B to A closes a cycle
  Bus-->>B: deadlock error
  B->>Bus: crash
  Bus-->>A: target crashed
```

### Go hosting

```mermaid
sequenceDiagram
  participant Go as Go host
  participant Program
  participant System
  participant Bus
  participant Counter as counter

  Go->>Program: Start()
  Program->>System: initialize declared instances
  System-->>Go: system
  Go->>System: Actor("counter")
  System-->>Go: ref
  Go->>System: Ask(ctx, ref, "add", 1)
  System->>Bus: deliver from host
  Bus->>Counter: add(1)
  Counter-->>Bus: 1
  Bus-->>System: 1
  System-->>Go: boq.Value
  Go->>System: Close()
```

`Start` does not send `start` to `main`. A hosted system stays alive until `Close`, even when it is idle.

### Shutdown

```mermaid
sequenceDiagram
  participant Driver as driver
  participant Bus
  participant System

  Driver->>Bus: last message finished
  Bus->>System: no running actors and no queued messages
  System->>System: mark stopping
  System->>Bus: stop every actor
  Bus-->>System: all stopped
  System->>System: return result to Program
```

The bus keeps one counter of messages that are queued or running. Sending increments it and finishing a message decrements it. When it reaches zero under `Run`, the system shuts down.

## Method policies

### Read-only methods

A method is mutating unless it is marked `read`. The compiler verifies every `read` method and rejects it if it, or anything it calls, does any of the following:

| Operation | Opcode |
|-----------|--------|
| Assign to a global | `OpSetGlobal` |
| Assign to a captured variable | `OpSetFree` |
| `++` or `--` on a global or captured variable | `OpPlusPlus`, `OpMinusMinus` |
| Assign to an `env` member | `OpSetMember` |
| Import a file or library | `OpImport` |
| Call `print` or a host function | `OpCall` on a builtin or host value |
| Call a function the compiler cannot identify | `OpCall` |

Local variables inside the method may change freely. Arrays and hashes have no in-place mutation in Boq, so reading them is safe. The pure builtins `len`, `first`, `last`, `rest`, `push`, `pop`, `split`, `join`, `bytes`, and `string` are allowed. `send`, `ask`, and `spawn` are allowed because they do not change the caller's state.

The analysis follows calls to functions bound with `const` and to methods of the same actor. A call through a `let` binding, a parameter, or an `env` member is treated as unknown and rejected.

### Parallel execution of reads

The actor's dispatcher reads the mailbox in order:

- A mutating message runs alone on the primary VM.
- A run of consecutive read messages is executed together, up to a reader limit that defaults to the number of CPUs.
- The next mutating message waits until that run finishes.

Reader VMs share the actor's globals and have their own stacks and frames. Each reader records its own waits in the cycle detector. They are created on demand and reused. Before any reader runs, every global slot is wrapped in a cell, so creating a closure in a reader never writes to the globals array.

### Delivery

| Policy | When the target is idle | When the target is busy |
|--------|-------------------------|-------------------------|
| `queue` | Queued and run next | Appended to the mailbox |
| `wait` | Run next | The sender is held until the target starts this message |
| `reject` | Run next | Refused with a busy error |

An actor is busy when it is running a message or has messages queued. For a `read` method, the actor also counts as available while it is running reads and has a free reader.

Mailboxes are bounded, with a default capacity of 1024. A `queue` message sent to a full mailbox fails with a mailbox-full error. A `wait` delivery uses the same timeout and cycle detection as `ask`.

Messages from one sender to one target are handled in the order they were sent.

## Failure and supervision

```mermaid
flowchart TD
  crash["Actor crashes"] --> kind{"Which actor?"}
  kind -->|"main"| stopAll["Stop the program with the error"]
  kind -->|"declared instance"| limit{"Under restart limit?"}
  limit -->|"yes"| restart["Restart that instance"]
  limit -->|"no"| stopAll
  kind -->|"spawned"| remove["Remove it"]
  crash --> links["Crash linked actors"]
  crash --> monitors["Notify monitors"]
```

- Any VM error inside a method crashes that actor. Other actors keep running.
- The root supervisor uses `one_for_one`: only the crashed instance restarts. The default limit is 3 restarts within 5 seconds.
- A restarted instance starts again from the shared start state and its instance arguments.
- Messages queued for the crashed actor are dropped. Callers waiting on an `ask` to it receive an error.
- Spawned actors are not restarted.
- Linking is two-way. If one linked actor crashes, the other crashes too.
- Monitoring is one-way. When the monitored actor stops or crashes, the monitor receives a `down(ref, reason)` message. The monitoring type must define `on down(ref, reason)`.
- A `send` to a stopped spawned actor is dropped. An `ask` to it fails.

## Ingestion: source to bytecode

```mermaid
flowchart LR
  source["app.boq"] --> lexer["Lexer"]
  lexer --> parser["Parser with contextual keywords"]
  parser --> ast["AST"]
  ast --> collect["Collect actor system"]
  collect --> compile["Compile shared state and actor types"]
  compile --> analyze["Purity and read analysis"]
  analyze --> bytecode["Bytecode with ActorSystem"]
  bytecode --> file[".boqc"]
  file --> runtime["Actor runtime"]
```

### Parsing

The lexer in [`lexer/lexer.go`](lexer/lexer.go) and the keyword table in [`token/token.go`](token/token.go) do not change. [`parser/parser.go`](parser/parser.go) recognizes the contextual keywords in `parseStatement` and in the identifier prefix parser.

New nodes in [`ast/`](ast/):

| Node | Holds |
|------|-------|
| `ActorStatement` | Name, parameters, body declarations, methods |
| `MethodStatement` | Name, parameters, body, read flag, delivery policy |
| `InstanceStatement` | Name, type, arguments |
| `MainStatement` | Instance name |
| `SpawnExpression` | Type, arguments |
| `MessageExpression` | `send` or `ask`, receiver, method, arguments |

[`internal/build/imports.go`](internal/build/imports.go) must walk these nodes so imports inside actor bodies still affect the build hash.

### System collection

Before compiling an app, a pass in [`internal/compiler/`](internal/compiler/) gathers every actor type, instance, and the `main` statement. It checks that names are unique, that each instance names a known type with the right number of arguments, and that `main` names a declared instance whose type has `start`.

### Compilation

```mermaid
flowchart TB
  shared["Shared declarations"] --> sharedCode["Bytecode.Instructions"]
  shared --> layout["Shared global slots 0 to S-1"]
  layout --> typeA["Counter: slots S onward"]
  layout --> typeB["Driver: slots S onward"]
  typeA --> initA["Counter init function"]
  typeA --> methodsA["Counter method functions"]
  typeB --> initB["Driver init function"]
  typeB --> methodsB["Driver method functions"]
```

1. Shared declarations compile into `Bytecode.Instructions`, as the top level does today.
2. Each actor type compiles in its own symbol table that starts after the shared globals. Every type reuses the slots from `S` onward, because an instance only ever runs one type.
3. The type's initializers become one init function that takes the type's parameters.
4. Each method becomes an ordinary `CompiledFunction`.
5. Each instance's arguments become a small function that returns them as an array. It runs in the new actor's VM after the shared initializers.
6. The purity analysis checks shared and instance initializers, and the read analysis checks `read` methods.

All of this shares one constant pool and one page table.

### New opcodes

These are appended after `OpGetModule` in [`internal/code/code.go`](internal/code/code.go), so existing opcode numbers stay the same.

| Opcode | Operands | Stack effect |
|--------|----------|--------------|
| `OpSpawn` | type index (2), arg count (1) | Pops args, pushes a ref |
| `OpSend` | method name constant (2), arg count (1) | Pops ref and args, pushes `null` |
| `OpAsk` | method name constant (2), arg count (1) | Pops ref and args, pushes the result |
| `OpInstance` | instance index (2) | Pushes the ref for a declared instance |
| `OpSelf` | none | Pushes the current actor's ref |

### `.boqc` layout

[`Bytecode.Save`](internal/compiler/bytecode.go) writes fields in order with `encoding/gob`. The new section goes at the end:

```text
Instructions
Constants
NumLocals
Pages
Externs
Exports
Kind
Name
Version
Author
Modules
NumGlobals    new
Actors        new, nil for scripts and libraries
```

`Load` treats a missing trailing field as empty, as it already does for the other optional fields, so older `.boqc` files still load. An app `.boqc` without an `Actors` section is rejected by `Run` with an error asking for a rebuild.

`formatVersion` in [`internal/build/build.go`](internal/build/build.go) changes from `boq-unit-4` to `boq-unit-5`, so cached apps are rebuilt.

### Diagnostics

| Code | Meaning |
|------|---------|
| `E0214` | Malformed actor, method, instance, or message syntax |
| `E0326` | Statement not allowed at the top level of `app.boq` |
| `E0327` | Actor syntax outside `app.boq` |
| `E0328` | Unknown actor type or instance |
| `E0329` | Invalid or missing `main` |
| `E0330` | Initializer is not pure |
| `E0331` | `read` method may mutate state |
| `E0332` | Unknown method or wrong argument count |

## VM changes

### Fixes carried over

These problems exist in [`internal/vm/vm.go`](internal/vm/vm.go) today and must be fixed before many VMs share a process.

| Problem | Fix |
|---------|-----|
| `pushFrame` increments `maxFramesUsed` on every push, so `callClosure` can reuse a frame that was never allocated | Track the highest frame actually allocated |
| Endless recursion, a top-level `return`, and too many locals panic Go | Return errors |
| `++` and `--` mutate the number object in place | Write a new number |
| An `import` inside a library function called later looks in the wrong unit | Closures carry their unit's pages |
| An imported file or library runs again for each importer | Run once per VM and share the result |

The import-once change also applies to [`internal/evaluator/`](internal/evaluator/evaluator.go) so the two engines agree.

### New capabilities

- **`vm.Call(fn, args)`** runs one function to completion and restores the stack and frames afterward, including after an error. The runtime wraps each method's `CompiledFunction` in a closure over the actor's globals.
- **Sized globals.** Each VM and each imported page allocates `NumGlobals` slots instead of the fixed 65,536. The REPL keeps the fixed size.
- **Bus port.** A VM holds a `BusPort`. The new opcodes fail with an error when no port is attached.
- **Output.** Each VM has its own writer. The system gives every actor a writer that serializes lines onto one destination.
- **Cancellation.** The VM checks a stop flag on backward jumps and calls, so shutdown can end a runaway loop.
- **Reader VMs.** A constructor creates a VM that shares another VM's globals.

### Isolation

| Value | Across actors |
|-------|---------------|
| Integer, float, boolean, string, bytes, null | Copied |
| Array, hash | Copied deeply |
| Actor reference | Passed as is |
| Closure, `env`, host object | Rejected with an error |

Host externs and modules are shared by every actor in a system, so host functions must be safe for concurrent use. `fs.chdir` still changes the working directory of the whole process.

## Host API and boqc

[`program.go`](program.go) gains:

```go
func (p *Program) Run(args ...string) error
func (p *Program) Start() (*System, error)

func (s *System) Actor(name string) (*Ref, error)
func (s *System) Spawn(typeName string, args ...any) (*Ref, error)
func (s *System) Send(ref *Ref, method string, args ...any) error
func (s *System) Ask(ctx context.Context, ref *Ref, method string, args ...any) (Value, error)
func (s *System) Close() error
```

- `Run` on an app starts the system, sends `start(args)` to `main`, and waits for quiescence.
- `Run` on a script or library behaves as it does today.
- Host calls use the same delivery policies as actor calls and convert values with [`convert.go`](convert.go).
- A host function may `Send` to any actor. If it calls `Ask` on the actor that is running it, that `Ask` waits until its context or the timeout expires, because the bus cannot tell that a host call came from inside an actor.
- The builder gains options for the ask timeout, mailbox capacity, reader limit, and restart limit.

[`cmd/boqc/main.go`](cmd/boqc/main.go) accepts `boqc appdir -- arg1 arg2`. Arguments after `--` are split off before flag parsing. Passing arguments to a script or library is an error. A directory, its `app.boq`, and its `.boqc` all run the same way.

## Rules

1. Each actor instance owns one VM and its own state.
2. Actors communicate only through the message bus.
3. Message data is copied. Only data and actor references cross between actors.
4. An actor handles messages in mailbox order. Only consecutive `read` messages may overlap.
5. The VM does not interpret `main`, delivery policies, or supervision.
6. Building an app runs no Boq code.
7. Shared initializers are pure and run once for each actor.
8. Actor syntax is legal only in `app.boq`.
9. A crash affects one actor unless links or the supervisor spread it.
10. Every blocking operation on the bus has a timeout and is checked for cycles.

## Migration

[`examples/app/app.boq`](examples/app/app.boq) becomes:

```boq
app "application-example";
version "0.1.0";
author "Boq";

import("math");

actor Main {
  on start() {
    print(add(2, 3));
    print(mul(3, 4));
  };
};

instance app_main = Main();
main app_main;
```

[`examples/demo/app.boq`](examples/demo/app.boq) moves its `main.run()` call into a `start` method the same way. [`examples/demo/main.boq`](examples/demo/main.boq) can keep exporting `main`, because `main` remains an identifier.

Tests that run code at the top level of an app in [`program_test.go`](program_test.go), [`cmd/boqc/main_test.go`](cmd/boqc/main_test.go), and [`internal/build/build_test.go`](internal/build/build_test.go) need an actor and a `main`. Build tests that execute app bytecode directly on a VM will only run the shared initializers.

[`internal/evaluator/evaluator.go`](internal/evaluator/evaluator.go) must reject the new AST nodes with an error, since unknown nodes are currently ignored.

## Order of work

```mermaid
flowchart LR
  fixes["1. VM fixes"] --> vmcall["2. vm.Call and sized globals"]
  vmcall --> syntax["3. Syntax and bytecode"]
  syntax --> runtime["4. System, bus, spawn, send, ask"]
  runtime --> policy["5. Delivery policies"]
  policy --> supervise["6. Supervision"]
  supervise --> reads["7. Read analysis and parallel reads"]
  reads --> host["8. Host API, examples, docs"]
```

Each step should leave `make test`, `go vet ./...`, and `gofmt -l .` clean. Step 4 is the breaking change for existing apps.

## Open questions

| Question | Starting position |
|----------|-------------------|
| Can libraries and imported files use `send` and `ask`? | Not at first. Allowing them later would let shared code message actors. |
| Can an app define its own supervisor tree? | Only the root supervisor at first. |
| Should a full mailbox slow the sender instead of failing? | Fail at first. Backpressure can come later. |
| Can host functions be marked pure for use in `read` methods? | Not at first. |
| Should actors support timers? | Later, as a delayed `send` from the bus. |
| Should the shared start state be computed once and cloned? | Run it per actor. Cloning closures is harder and only saves startup time. |
