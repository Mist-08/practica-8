# Práctica 8. Lenguajes y sistemas operativos en contenedores

Luis Mora Sosa · 22130836 · Desarrollo Web FullStack 2

Programas ejecutados en contenedores de Docker, sin instalar los lenguajes en la computadora.
Los comandos se ejecutan en PowerShell, dentro de cada subcarpeta.

| Carpeta | Parte |
|---|---|
| `versiones/` | `hola.py` con Python 3.13, 3.9 y 3.14 |
| `lenguajes/` | "Hola" en JavaScript, Java, Go y PHP con sus imágenes oficiales |
| `imagenes/` | Dockerfile propios: `hola-javascript` y `hola-php` |
| `distribuciones/` | Ubuntu, Debian, Alpine y Rocky Linux |

## Versiones de Python

```powershell
cd versiones
docker run --rm -v "${PWD}:/app" -w /app python:3.13-slim python hola.py
docker run --rm -v "${PWD}:/app" -w /app python:3.9-slim python hola.py
docker run --rm -v "${PWD}:/app" -w /app python:3.14-slim python hola.py
```

## Otros lenguajes

```powershell
cd lenguajes/javascript; docker run --rm -v "${PWD}:/app" -w /app node:24-alpine node hola.js
cd ../java;             docker run --rm -v "${PWD}:/app" -w /app eclipse-temurin:25-jdk java Hola.java
cd ../go;               docker run --rm -v "${PWD}:/app" -w /app golang:1.26-alpine go run hola.go
cd ../php;              docker run --rm -v "${PWD}:/app" -w /app php:8.4-cli-alpine php hola.php
```

## Imágenes propias

```powershell
cd imagenes/javascript; docker build -t hola-javascript .; docker run --rm hola-javascript
cd ../php;              docker build -t hola-php .;        docker run --rm hola-php
docker image ls
```
