# Agent Guide — `tinywasm/module`

Constraints for agents working on this library. Read this before any change.

---

## Construction Harness — the TinyWasm way (read first)

The typed, explicit code **is** the harness. Whoever writes against this library is
often an agent that does **not** know it; they must produce correct code guided only
by the signatures, and the compiler must **reject** whatever is wrong. Correctness
lives in the compiler and the signatures, not in a manual you must remember. A
harness moves correctness to the compiler; a manual moves it to the reader — the
first is orders of magnitude more reliable for someone with no context.

Every public API must hold to these principles:

1. **Typed over `any`.** No generic holes (`func(...any)`, `interface{}`) in the
   API — intent-typed methods, like the `tinywasm/json` writer (`String`, `Int`,
   `Bool`, `Object`, `Array`). `any` is allowed **only** at the I/O edge, never in
   the data. **Reuse already-declared types** (e.g. `fmt.KeyValue`) instead of
   inventing new ones. Generics with an `any` constraint are the same hole in
   disguise: a signature that does not name its real type is not self-describing.
2. **Explicit over implicit.** The name declares the intent; reading the call is
   enough to know what it does, without opening the implementation.
3. **Illegal states unrepresentable.** If something must not happen, it must not be
   writable. One intent = one path, typed to demand exactly what it needs.
4. **One way to do each thing.** A single construction pattern, with no alternatives
   that force a choice or a trip to the docs.
5. **Minimal public surface.** Export exactly what the author uses; internal
   machinery stays unexported — you cannot misuse what you cannot see.
6. **Fail at compile time, not at runtime.** Order of preference to catch an error:
   compile error → noisy dev-mode diagnostic → (never) silent failure.
7. **Self-describing signatures.** Autocomplete must be enough to build. If using
   the API needs a long document, the API is incomplete.

**Litmus test:** if an agent with no context produces correct code guided only by
autocomplete and a few-line example, the harness is closed. If it needs a manual to
avoid mistakes, something is still untyped.

---

## Scope — single responsibility

This library declares **only** the identity contract shared by every orchestrable
module of an isomorphic app: an interface with a single `ModelName() string` method.
That is all — no struct, no constructor, no machinery. An identity contract runs
nothing.

- **Zero dependencies.** `go.mod` has no `require` block. Never import `net`, any UI
  package, or any other ecosystem library. Identity is the one thing every module
  has regardless of its transport or its UI, so it must not drag any of them in.
- **Isomorphic.** Compiles identically for the native target (`!wasm`) and for
  `wasm`. No build tags.
- **Interfaces only.** The contract is an interface others embed, never redeclare.
  If a UI or router library needs identity, it embeds this `Module`.

---

## Testing

```bash
go install github.com/tinywasm/devflow/cmd/gotest@latest
gotest
```

- `gotest`, never `go test`. Stdlib assertions only. Dual WASM/stdlib.
- The meaningful test here is a compile-time assertion: `var _ Module = (*fake)(nil)`
  for a type that has `ModelName() string`, and the guarantee that a type without it
  does not compile when assigned to `Module`. Publish with `gopush 'message'`.

---

## Documentation First

Update docs **before** code and before `gopush`: keep `docs/PLAN.md` and (when
present) `docs/ARCHITECTURE.md` in sync with the contract, and re-index `README.md`
so every `docs/` file is linked. Diagrams use `flowchart TD`, no `subgraph`, `<br/>`
for line breaks.
