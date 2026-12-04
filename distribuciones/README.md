# Cuatro distribuciones de Linux en contenedores

Ejecutadas en Docker Desktop 29.10.1 (Windows 11, WSL 2) el 4 de diciembre de 2026.

```powershell
docker run -it --rm -e DEBIAN_FRONTEND=noninteractive ubuntu:24.04 sh -c "cat /etc/os-release; apt-get update -qq; apt-get install -y -qq curl > /dev/null; curl -I https://www.djangoproject.com"
docker run -it --rm -e DEBIAN_FRONTEND=noninteractive debian:trixie sh -c "cat /etc/os-release; apt-get update -qq; apt-get install -y -qq curl > /dev/null; curl -I https://www.djangoproject.com"
docker run -it --rm alpine:3.22 sh            # cat /etc/os-release; apk add curl; curl -I ...
docker run -it --rm rockylinux/rockylinux:9 sh # cat /etc/os-release; curl --version; dnf install -y --allowerasing curl; curl -I ...
```

## Tabla comparativa

| | Ubuntu | Debian | Alpine | Rocky Linux |
|---|---|---|---|---|
| Imagen | `ubuntu:24.04` | `debian:trixie` | `alpine:3.22` | `rockylinux/rockylinux:9` |
| Versión (`/etc/os-release`) | 24.04.5 LTS (Noble Numbat) | 13.8 (trixie) | 3.22.8 | 9.9 (Blue Onyx) |
| Familia | Debian | Debian | Independiente (musl + BusyBox) | Red Hat (RHEL) |
| Gestor de paquetes | `apt` (`.deb`) | `apt` (`.deb`) | `apk` | `dnf` (`.rpm`) |
| Comando para instalar curl | `apt update` + `apt install -y curl` | `apt update` + `apt install -y curl` | `apk add curl` | `dnf install -y --allowerasing curl` |
| ¿Trae curl? | No | No | No (solo `wget` de BusyBox) | Sí, `curl-minimal` 7.76.1 |
| Tamaño en disco (`docker image ls`) | 119 MB | 187 MB | 12.9 MB | 266 MB |
| Tamaño de descarga (CONTENT SIZE) | 31.7 MB | 52.6 MB | 3.88 MB | 69.1 MB |
| Para qué la usaría | Desarrollo general y servidores; tiene la mayor cantidad de documentación y paquetes | Base estable para imágenes de producción; las imágenes oficiales `python:3.13-slim-trixie` están hechas sobre ella | Imágenes muy pequeñas (como `node:24-alpine` y `php:8.4-cli-alpine`), herramientas y microservicios | Probar en local lo mismo que corre en un servidor de la familia RHEL, como el `nodo3` del curso |

En Rocky Linux la imagen ya incluye `curl-minimal`, que choca con el paquete `curl` completo; por eso `dnf` necesita `--allowerasing`, que quita `curl-minimal` e instala `curl`.

## ¿Qué pasó con curl la siguiente vez?

Al abrir otra vez `ubuntu:24.04`, `curl --version` respondió `curl: not found`. Con `--rm` el contenedor se borra al salir, y los paquetes instalados vivían solo en la capa de escritura de **ese contenedor**. La imagen es de solo lectura y no cambió, así que cada contenedor nuevo empieza otra vez desde la imagen original, sin curl. Para que curl quedara de forma permanente habría que agregarlo a la imagen con un Dockerfile (`RUN apt-get update && apt-get install -y curl`). En Rocky Linux pasaría lo mismo: el siguiente contenedor volvería a tener `curl-minimal`, no el `curl` completo.
