# Servidor DUHTP

Implementacion del protocolo **DUHTP** (Dumb HTTP), un protocolo minimalista sobre TCP inspirado en HTTP/1.1.

## Stack

- **Lenguaje:** Go 1.26
- **Dependencias:** Solo stdlib (net, bufio, os, path/filepath)
- **Tests:** stdlib `testing` + `net.Pipe` para tests de integracion

## Protocolo

DUHTP es un protocolo de texto plano sobre TCP, peticion → respuesta → cierra conexion.

### Peticion

```
DUHTP 1.0\r\n
GET <ruta>\r\n
[Header: valor\r\n]...
\r\n
```

- Solo soporta metodo `GET`
- Sin body en la peticion

### Respuesta

```
DUHTP 1.0 <codigo> <texto>\r\n
Content-Type: <mime>\r\n
Content-Length: <N>\r\n
\r\n
<cuerpo>
```

### Codigos de estado

| Codigo | Significado          |
|--------|----------------------|
| 200    | OK                   |
| 204    | No Content           |
| 400    | Bad Request          |
| 404    | Not Found            |
| 405    | Method Not Allowed   |
| 500    | Internal Server Error|

## Endpoints

- `GET /archivo` → sirve archivo desde el directorio `www/`
- `GET /` → sirve `www/index.txt`

### Content-Type

Segun extension del archivo: `.html`, `.js`, `.css`, `.txt`, `.json`, `.png`, `.jpg`, `.gif`. Por defecto `text/plain`.

## Arquitectura

```
duhtp server/
├── cmd/client/main.go   → Cliente DUHTP por CLI
├── www/hello.txt        → Archivo estatico de ejemplo
├── main.go              → Servidor DUHTP
└── main_test.go         → Tests unitarios y de integracion
```

### Flujo del servidor

1. Escucha en `:6767` (TCP)
2. Por cada conexion entrante lanza una goroutine
3. Parsea la linea de protocolo, la linea de request y los headers
4. Valida que el metodo sea GET
5. Resuelve la ruta contra el directorio `www/` (con proteccion contra path traversal)
6. Lee el archivo y responde con 200 + contenido, o con el codigo de error correspondiente

### Seguridad

- **Path traversal prevention:** La funcion `resolvePath` normaliza la ruta con `filepath.Clean` y verifica que el resultado final este dentro del directorio `www/` usando `filepath.Abs`.

## Uso

### Iniciar servidor

```bash
go run main.go
# DUHTP server listening on :6767
```

### Cliente CLI

```bash
# Consultar un archivo
go run cmd/client/main.go /hello.txt

# Consultar con headers
go run cmd/client/main.go /hello.txt User-Agent: test-cliente
```

### Ejemplo de sesion

```
$ go run cmd/client/main.go /hello.txt
>>> Enviando request:
DUHTP 1.0
GET /hello.txt

<<< DUHTP 1.0 200 OK
<<< Content-Type: text/plain
<<< Body: Esta es una respuesta de prueba del servidor de DUHTP
```

## Tests

```bash
go test -v -count=1 .
```

Cubren:
- Parseo de requests (validos, invalidos, headers malformados)
- Formateo de respuestas (200, 404, 204, headers personalizados, body nil)
- Resolucion de rutas (normalizacion, path traversal, subdirectorios)
- Content-Type por extension
- Integracion con `net.Pipe` (archivo existe, raiz, 404, request invalido, metodo incorrecto, subdirectorios, headers)

## Consumir desde el navegador

TCP raw no es accesible desde el navegador directamente. Opciones:

### Opcion A (recomendada)
Proxy HTTP → DUHTP. Servidor intermedio (Node.js/Python/Go) que recibe `fetch()` del frontend y traduce a TCP DUHTP.

### Opcion B
Agregar soporte de WebSocket al servidor DUHTP para comunicacion directa desde el frontend.

### Opcion C
Service Worker + API de sockets nativos (solo Chrome extension).
