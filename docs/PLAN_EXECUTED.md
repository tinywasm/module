# Plan — `github.com/tinywasm/module`: contrato de identidad

> Pieza de lego con **responsabilidad única**: declarar la identidad que comparte
> todo módulo orquestable de una aplicación isomórfica (servidor + cliente wasm).
> Esta librería es autocontenida: no referencia ninguna otra pieza.

---

## Reglas de Desarrollo

Las reglas del arnés (tipado sobre `any`, explícito sobre implícito, superficie
mínima, fallar en compilación, firmas autodescriptivas) viven en el **`AGENTS.md` de
la raíz de esta librería** (se crea al scaffolding de la pieza) — léelo antes de
cualquier cambio. Este PLAN no las repite.

Restricciones propias de esta pieza, que definen su razón de ser:

- **Cero dependencias.** No importa nada: ni red, ni UI, ni otra librería del
  ecosistema. La identidad es lo único que todo módulo tiene con independencia de su
  transporte o su UI. Su `go.mod` no lleva bloque `require`.
- **Isomórfico.** Compila igual en el objetivo nativo (`!wasm`) y en `wasm`; sin
  etiquetas de construcción.

---

## Responsabilidad única

Un ecosistema de módulos reutilizables necesita **un solo** tipo que exprese
"esto es un módulo y así se identifica". Ese tipo no puede vivir dentro de una
librería de UI ni de red, porque entonces cualquiera que solo necesite la
identidad arrastraría esas dependencias. Por eso la identidad es su propia pieza.

`ModelName()` es la clave estable de un módulo: se usa como *slug* de ruta, como
*hash* de navegación y como *id* de elemento en el DOM. Es el mismo método que los
modelos de datos ya exponen, de modo que no se introduce un concepto nuevo: se
**centraliza** el que ya existía disperso.

---

## Contrato

```go
// Package module declara el contrato de identidad compartido por toda unidad
// orquestable de una aplicación isomórfica tipo-CMS de tinywasm.
package module

// Module es la identidad que comparte toda unidad orquestable.
//
// ModelName devuelve el slug estable usado como clave de ruta, hash de navegación
// e id de DOM. Se declara aquí una sola vez para que chasis de UI, routers y
// hosts referencien un único tipo en lugar de duplicarlo.
type Module interface {
	ModelName() string
}
```

Ese es **todo** el paquete. No hay struct, ni constructor, ni maquinaria interna:
un contrato de identidad no ejecuta nada.

---

## Pasos de implementación

1. `go.mod` con únicamente la ruta del módulo y la versión de Go. **Sin bloque
   `require`.**
2. Un solo archivo con la interfaz `Module` y su documentación.
3. Verificar cero dependencias y compilación en ambos objetivos.

---

## Estrategia de pruebas y criterios de aceptación

- **Cero dependencias:** `go list -m all` debe listar únicamente este módulo.
- **Doble objetivo:** compila con el toolchain nativo y con `GOOS=js GOARCH=wasm`.
- **Prueba de fuego del arnés:** un tipo cualquiera con método `ModelName() string`
  satisface `Module` sin importar nada más; un tipo sin ese método no compila al
  asignarse a `Module`. Un test de aserción en tiempo de compilación
  (`var _ Module = (*fake)(nil)`) documenta y verifica esto.

---

## Cómo lo consumen otras piezas

Cualquier librería que necesite exigir identidad **embebe** este contrato en el
suyo, en lugar de redeclarar `ModelName() string`. Ejemplo de una capacidad de UI
definida en otra librería:

```go
type UIModule interface {
	module.Module            // aporta ModelName()
	Nav() SomeViewDescriptor // método propio de esa librería
}
```

Así la identidad queda declarada una sola vez en todo el ecosistema.
