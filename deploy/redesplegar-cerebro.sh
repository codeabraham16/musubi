#!/usr/bin/env bash
#
# redesplegar-cerebro.sh — reemplaza el binario del cerebro central, con vuelta atrás automática.
#
# ─────────────────────────────────────────────────────────────────────────────────────────────
# POR QUÉ ESTE DESPLIEGUE NO ES COMO LOS OTROS
#
# En este servidor `musubi-brain.service` y `musubi-agente.service` COMPARTEN EJECUTABLE
# (/usr/local/bin/musubi). Así que «actualizar el agente» no existe: cualquier cambio del binario
# es un redespliegue del cerebro, con su ventana de indisponibilidad.
#
# Y el esquema es UNA PUERTA DE UNA SOLA DIRECCIÓN. `applyMigrations` es fail-closed: un binario
# viejo se NIEGA a abrir una base migrada por uno nuevo. Eso está bien —evita que dos versiones
# se pisen— pero significa que **volver atrás el binario no alcanza**: hay que volver atrás
# también la base. Por eso este script saca su propio respaldo antes de tocar nada, y el rollback
# restaura LAS DOS COSAS.
#
# ─────────────────────────────────────────────────────────────────────────────────────────────
# CÓMO VERIFICA, Y POR QUÉ NO ALCANZA `systemctl is-active`
#
# Ya pasó en este servidor: `systemctl is-active` decía `active` y el proceso corría un binario
# BORRADO (`/proc/PID/exe -> ...(deleted)`), o sea que el reemplazo no había tomado efecto y todo
# se veía bien. Acá se compara el INODO del ejecutable del proceso contra el del archivo en disco.
#
# Uso:  sudo ./redesplegar-cerebro.sh /ruta/al/binario-nuevo <sha256-esperado>
set -uo pipefail

log(){ printf '\033[36m▶ %s\033[0m\n' "$*"; }
ok(){  printf '\033[32m✓ %s\033[0m\n' "$*"; }
aviso(){ printf '\033[33m! %s\033[0m\n' "$*"; }
# Código de salida del redespliegue. Se pone en 1 si el verificador divergió o no pudo mirar: el
# binario queda desplegado igual (por eso no se aborta), pero terminar en 0 sería decir que el
# redespliegue salió bien cuando su propia comprobación dice que no, o que no se sabe.
SALIDA=0
die(){ printf '\033[31m✗ %s\033[0m\n' "$*" >&2; exit 1; }

NUEVO="${1:-}"; SHA_ESPERADO="${2:-}"
DESTINO="/usr/local/bin/musubi"
HOME_CEREBRO="${MUSUBI_HOME:-/home/musubi/musubi-brain}"
BASE="$HOME_CEREBRO/.musubi/memory.db"
SERVICIOS=(musubi-brain musubi-agente musubi-dashboard)
# ── Y LAS UNIDADES DE USUARIO, QUE ESTE GUION IGNORABA Y TAMBIÉN CORREN ESTE BINARIO ─────────
#
# Medido el 2026-09-08 en el central, con el redespliegue anterior ya hecho:
#
#	pid 2892216  musubi daemon      exe: /usr/local/bin/musubi (deleted)   ← 6 días
#	pid 1048700  musubi serve       exe: /usr/local/bin/musubi
#	pid 1048702  musubi dashboard   exe: /usr/local/bin/musubi
#	pid 1121750  musubi agent       exe: /usr/local/bin/musubi
#
# El del binario BORRADO es un `musubi daemon` que lanza `musubi-gateway.service` —el bot de
# Telegram— como su servidor MCP. Este guion reiniciaba tres unidades y ninguna era ésa, así que
# ese proceso sobrevivía a cada despliegue corriendo el ejecutable anterior. Y no es un detalle
# de higiene: hasta que se desplegó el arreglo del ciclo de memoria, ESE proceso era el ÚNICO que
# corría el mantenimiento del cerebro.
#
# VAN APARTE Y NO EN SERVICIOS porque son unidades de USUARIO (uid 1000), no del sistema: un
# `systemctl stop musubi-gateway` como root no las encuentra. Hay que ir por `--user` con su
# XDG_RUNTIME_DIR, que —contra lo que decía nuestra nota— SÍ funciona sin sesión interactiva.
SERVICIOS_USUARIO=(musubi-gateway musubi-whatsapp)
UID_MUSUBI=1000

[[ $EUID -eq 0 ]] || die "hay que correrlo como root: reemplaza $DESTINO y reinicia unidades del sistema"
[[ -n "$NUEVO" && -f "$NUEVO" ]] || die "uso: sudo $0 /ruta/al/binario-nuevo <sha256-esperado>"
# EL SHA ESPERADO ES OBLIGATORIO Y TIENE QUE VENIR DE AFUERA. Convertir este `die` en un
# `|| SHA_ESPERADO="$(sha256sum "$NUEVO" ...)"` deja la comparación de abajo comparando el archivo
# contra sí mismo: vacuamente cierta, imposible de poner en rojo, e idéntica a una que funciona.
# Es A111 letra por letra: la comparación del esquema contra un número tipeado a mano, que con la
# base ya ocho migraciones más arriba pasó seis redespliegues sin comprobar nada.
# Lo sostienen, en internal/mcp: despliegue_verificacion_forma_test.go (una comparación no puede
# tener sus dos lados salidos del `sha256sum` del mismo artefacto) y
# despliegue_verificacion_corrida_test.go (corre este tramo sin sha y exige que frene).
[[ -n "$SHA_ESPERADO" ]] || die "falta el sha256 esperado. NO se despliega un binario sin verificar: una descarga truncada devuelve éxito igual (ya pasó)"

# ── El binario es el que se verificó, y no otro ──────────────────────────────────────────────
SHA_REAL="$(sha256sum "$NUEVO" | cut -d' ' -f1)"
[[ "$SHA_REAL" == "$SHA_ESPERADO" ]] || die "el sha256 no coincide.
    esperado: $SHA_ESPERADO
    real:     $SHA_REAL
  No se despliega. Volvé a subir el binario."
ok "sha256 verificado"

# ── EL BINARIO NUEVO TIENE QUE DECIR SU VERSIÓN, Y TIENE QUE DECIRLA ANTES DE TOCAR NADA ─────
#
# Medido el 2026-12-21, desplegando la 0.150.0: el binario se bajó con `curl -o`, que lo deja en
# 0644, y esta línea era `VERSION_NUEVA="$("$NUEVO" version 2>&1 | head -1)"`. El `2>&1` metió el
# «Permission denied» de bash en la variable, el `| head -1` se comió el código de salida, y el
# guion SIGUIÓ: sacó el respaldo, detuvo los tres servicios, instaló, arrancó, y recién en la
# verificación comparó `musubi v0.150.0` contra «…: Permission denied» y volvió atrás. Restaurar
# la base del cerebro central por un permiso de archivo que se podía ver antes de empezar.
#
# Lo que no contesta su versión acá no está en condiciones de reemplazar al cerebro. Se exige el
# código de salida 0 Y la forma de una versión (`musubi 0.149.0-main.250c750` o `musubi
# v0.150.0`): un binario que sale en 0 imprimiendo un panic o la ayuda tampoco sirve. Y el caso
# más común, el bit de ejecución, se dice con su arreglo.
[[ -x "$NUEVO" ]] || die "el binario nuevo no es ejecutable: $NUEVO
  Una descarga con \`curl -o\` lo deja así. Corré:  chmod +x $NUEVO   y volvé a correr este guion.
  No se tocó nada."
if ! SALIDA_VERSION="$("$NUEVO" version 2>&1)"; then
  die "el binario nuevo no contestó \`version\` (salió con error). No se tocó nada. Dijo:
$(head -3 <<<"$SALIDA_VERSION")"
fi
VERSION_NUEVA="$(head -1 <<<"$SALIDA_VERSION")"
[[ "$VERSION_NUEVA" =~ ^musubi\ v?[0-9]+\.[0-9]+\.[0-9]+ ]] || die "el binario nuevo contestó \`version\` con algo que no es una versión: «${VERSION_NUEVA}». No se tocó nada."
VERSION_VIEJA="$("$DESTINO" version 2>&1 | head -1)"
log "de:  $VERSION_VIEJA"
log "a:   $VERSION_NUEVA"

# ── El punto de retorno. Antes de tocar NADA. ────────────────────────────────────────────────
SELLO="$(date +%Y%m%d-%H%M%S)"
RESPALDO="$HOME_CEREBRO/.musubi/backups/pre-redespliegue-$SELLO.db"
BIN_VIEJO="/usr/local/bin/musubi.antes-de-$SELLO"

log "sacando el punto de retorno"
mkdir -p "$(dirname "$RESPALDO")"
# La API de respaldo de SQLite, no un `cp`: el cerebro está escribiendo y un cp en caliente puede
# dejar una base a medio escribir que parece buena hasta que se la necesita.
python3 - "$BASE" "$RESPALDO" <<'PY' || die "no se pudo respaldar la base. SIN RESPALDO NO SE SIGUE."
import sqlite3, sys
src, dst = sys.argv[1], sys.argv[2]
s = sqlite3.connect(src); d = sqlite3.connect(dst)
s.backup(d); d.close(); s.close()
PY
[[ -s "$RESPALDO" ]] || die "el respaldo salió vacío. No se sigue."
cp -a "$DESTINO" "$BIN_VIEJO" || die "no se pudo apartar el binario viejo"
VERSION_BASE="$(python3 -c "import sqlite3,sys;print(sqlite3.connect(sys.argv[1]).execute('PRAGMA user_version').fetchone()[0])" "$RESPALDO")"
ok "respaldo: $RESPALDO (esquema $VERSION_BASE)"
ok "binario viejo: $BIN_VIEJO"

# ── volver_atras deshace LAS DOS COSAS, porque el esquema no vuelve solo ─────────────────────
volver_atras(){
  aviso "VOLVIENDO ATRÁS: $1"
  systemctl stop "${SERVICIOS[@]}" 2>/dev/null
  cp -a "$BIN_VIEJO" "$DESTINO"
  cp -a "$RESPALDO" "$BASE"
  # El WAL y el SHM de la base migrada no pueden sobrevivir a la restauración.
  rm -f "$BASE-wal" "$BASE-shm"
  chown musubi:musubi "$BASE"
  systemctl start "${SERVICIOS[@]}" 2>/dev/null
  sleep 5
  if systemctl is-active --quiet musubi-brain; then
    aviso "vuelta atrás COMPLETA: binario $VERSION_VIEJA y base en esquema $VERSION_BASE"
  else
    die "LA VUELTA ATRÁS TAMBIÉN FALLÓ. El respaldo está en $RESPALDO y el binario en $BIN_VIEJO; hay que restaurarlos a mano y mirar: journalctl -u musubi-brain -n 50"
  fi
  exit 1
}

# ── El cambio ────────────────────────────────────────────────────────────────────────────────
log "deteniendo ${SERVICIOS[*]}"
systemctl stop "${SERVICIOS[@]}" || volver_atras "no se pudieron detener los servicios"

install -m 0755 -o root -g root "$NUEVO" "$DESTINO" || volver_atras "no se pudo instalar el binario nuevo"
ok "binario reemplazado"

log "arrancando (acá corren las migraciones que traiga el binario nuevo)"
systemctl start "${SERVICIOS[@]}" || volver_atras "no arrancaron los servicios"
sleep 8

# ── VERIFICAR. Que arranque no prueba que quedó útil. ────────────────────────────────────────
log "verificando"

systemctl is-active --quiet musubi-brain || volver_atras "musubi-brain no quedó activo"

# El inodo, no el `is-active`: un proceso puede estar corriendo el binario BORRADO.
PID="$(systemctl show -p MainPID --value musubi-brain)"
INODO_PROC="$(stat -Lc %i "/proc/$PID/exe" 2>/dev/null || echo x)"
INODO_DISCO="$(stat -c %i "$DESTINO")"
[[ "$INODO_PROC" == "$INODO_DISCO" ]] || volver_atras "el proceso corre OTRO binario que el que está en disco (inodo $INODO_PROC vs $INODO_DISCO): el reemplazo no tomó efecto"
ok "el proceso corre el binario nuevo (inodo verificado)"

VERSION_CORRIENDO="$("$DESTINO" version 2>&1 | head -1)"
[[ "$VERSION_CORRIENDO" == "$VERSION_NUEVA" ]] || volver_atras "la versión en disco no es la que se instaló"

# ── LA MIGRACIÓN SE VERIFICA CONTRA LO QUE PIDE EL BINARIO, NO CONTRA UN NÚMERO TIPEADO ─────
#
# Acá decía `-ge 37`, escrito a mano cuando la última migración era la 37. Entre la 37 y la 44 esa
# línea siguió pasando y dejó de verificar NADA: 44 ≥ 37 es cierto, y también lo sería si la
# migración se hubiera quedado a mitad de camino en la 40. Una comprobación que no puede ponerse
# roja se ve idéntica a una que funciona — el defecto que este repo persigue en todos lados menos,
# hasta hoy, en la herramienta que lo despliega.
#
# El binario dice a qué esquema apunta (`version --esquema`), así que la comprobación se actualiza
# sola con cada migración nueva y nadie tiene que acordarse. Y se exige IGUALDAD, no `-ge`: un
# esquema MAYOR que el que este binario conoce significa que la base la migró un binario más nuevo
# —o sea que este despliegue es un rollback silencioso—, y `applyMigrations` se niega a abrirla.
# Que ese caso se vea acá, y no como un cerebro que no arranca, ahorra el peor diagnóstico posible.
ESPERADO="$("$DESTINO" version --esquema 2>/dev/null || echo "")"

# «NO PUDE LEER» NO ES «LEÍ CERO», Y ACÁ LA DIFERENCIA ES DESTRUCTIVA.
#
# Esta línea decía `... 2>/dev/null || echo 0` hasta el 2026-09-11. Cualquier motivo por el que la
# lectura fallara —python3 ausente, el módulo sqlite3 sin compilar, la base bloqueada, una ruta
# equivocada— dejaba `ESQUEMA=0`, y `0 != 54` caía derecho en `volver_atras`. O sea que NO PODER
# MEDIR el esquema tiraba abajo un despliegue que podía estar perfecto, y el mensaje acusaba la
# causa equivocada: «la migración no llegó», cuando la migración sí había llegado y lo que falló
# fue el instrumento.
#
# Y `volver_atras` no es sólo volver el binario: hace `cp -a "$RESPALDO" "$BASE"` y borra el WAL,
# o sea que REVIERTE LA BASE. Un cero que significa «no sé» disparando una restauración de datos.
#
# LA REGLA CORRECTA YA ESTABA ESCRITA ACÁ ABAJO, PARA EL HERMANO: cuando el BINARIO no sabe decir
# su esquema, se avisa y se sigue porque «no es motivo para tirar abajo un despliegue». Lo mismo
# vale cuando el que no sabe decirlo es el disco. La regla estaba en un lado y no en el otro.
#
# Se exige además que lo leído sea un NÚMERO: el productor es un `python3 -c` y el consumidor una
# comparación de shell, y sin nadie en el medio una salida rara entraría como si fuera un esquema.
ESQUEMA=""
if LEIDO="$(python3 -c "import sqlite3,sys;print(sqlite3.connect(sys.argv[1]).execute('PRAGMA user_version').fetchone()[0])" "$BASE" 2>/dev/null)" \
   && [[ "$LEIDO" =~ ^[0-9]+$ ]]; then
  ESQUEMA="$LEIDO"
fi

if [[ -z "$ESQUEMA" ]]; then
  # NO SE VUELVE ATRÁS: no se midió nada, así que no hay nada que contradiga al despliegue. Lo que
  # sigue —que /healthz conteste 200— es una verificación REAL y sobrevive a esto; y si la
  # migración de verdad no hubiera corrido, `applyMigrations` falla cerrado al abrir la base.
  aviso "no se pudo LEER el esquema de la base (¿python3 sin sqlite3, base bloqueada, ruta mala?): la migración quedó SIN verificar. Este binario apunta a: ${ESPERADO:-desconocido}"
elif [[ -z "$ESPERADO" ]]; then
  # Un binario anterior a `--esquema` no puede decirlo. Se sigue —no es motivo para tirar abajo un
  # despliegue— pero se DECLARA, porque el resto de este bloque queda sin verificar.
  aviso "este binario no sabe decir su esquema (\`version --esquema\`): la migración quedó SIN verificar. Esquema en disco: $ESQUEMA"
elif [[ "$ESQUEMA" != "$ESPERADO" ]]; then
  volver_atras "la migración no llegó: el esquema quedó en $ESQUEMA y este binario apunta a $ESPERADO"
else
  ok "esquema migrado y verificado contra el binario: $VERSION_BASE → $ESQUEMA"
fi

# Que responda de verdad, no que el puerto esté abierto.
# Se exige 200, no «cualquier respuesta»: un cerebro que arrancó y contesta 503 está roto
# igual, y aceptar el 503 sería otra verificación que pasa por el motivo equivocado.
for i in $(seq 1 20); do
  CODIGO="$(curl -s -o /dev/null -w '%{http_code}' -m 5 http://127.0.0.1:7717/healthz 2>/dev/null || echo 000)"
  [[ "$CODIGO" == "200" ]] && break
  sleep 1
done
[[ "$CODIGO" == "200" ]] || volver_atras "/healthz devolvió $CODIGO (se esperaba 200) después de 20 s"
ok "el cerebro contesta sano (HTTP 200 en /healthz)"

for u in "${SERVICIOS[@]}"; do
  systemctl is-active --quiet "$u" && ok "$u activo" || aviso "$u NO quedó activo — miralo con: journalctl -u $u -n 30"
done

# ── Las unidades de USUARIO que corren este mismo binario ────────────────────────────────────
#
# Se reinician DESPUÉS de que el cerebro quedó verificado: si algo salió mal arriba, ya volvimos
# atrás y estas unidades nunca se tocaron. Reiniciarlas antes sería apagar el bot para después
# descubrir que el despliegue no servía.
log "reiniciando las unidades de usuario que corren este binario"
for u in "${SERVICIOS_USUARIO[@]}"; do
  if sudo -u "#$UID_MUSUBI" XDG_RUNTIME_DIR="/run/user/$UID_MUSUBI" systemctl --user restart "$u" 2>/dev/null; then
    ok "$u reiniciado (toma el binario nuevo)"
  else
    SALIDA=1
    aviso "no se pudo reiniciar $u. Queda corriendo el ejecutable ANTERIOR (borrado del disco). Mirá:
    sudo -u '#$UID_MUSUBI' XDG_RUNTIME_DIR=/run/user/$UID_MUSUBI systemctl --user status $u"
  fi
done

# ── NADIE PUEDE QUEDAR CORRIENDO EL BINARIO BORRADO ──────────────────────────────────────────
#
# Ésta es la comprobación que hace innecesario acordarse de la lista de arriba. Las listas
# envejecen —la de este guion se quedó tres años sin el gateway— y la próxima unidad que alguien
# agregue tampoco va a estar. Esto no mira una lista: mira el KERNEL. Cualquier proceso cuyo
# ejecutable sea el que acabamos de reemplazar y ya no exista en disco aparece acá, se llame como
# se llame y lo lance quien lo lance.
#
# No vuelve atrás el despliegue —el cerebro está sano y volver sería peor— pero termina en 1: un
# proceso viejo escribiendo sobre una base recién migrada es exactamente el estado que este repo
# no quiere descubrir por casualidad tres semanas después.
REZAGADOS=""
for d in /proc/[0-9]*; do
  exe="$(readlink "$d/exe" 2>/dev/null)" || continue
  case "$exe" in
    "$DESTINO (deleted)") REZAGADOS="$REZAGADOS ${d#/proc/}" ;;
  esac
done
if [[ -n "$REZAGADOS" ]]; then
  SALIDA=1
  aviso "quedan procesos corriendo el binario ANTERIOR (borrado del disco):$REZAGADOS
  Escriben sobre una base que este despliegue acaba de migrar. Identificalos con:
    for p in$REZAGADOS; do tr '\\0' ' ' < /proc/\$p/cmdline; echo; done
  y reiniciá la unidad que los lanza."
else
  ok "ningún proceso quedó en el binario anterior"
fi

echo
ok "REDESPLIEGUE COMPLETO — $VERSION_NUEVA"
echo

# ── EL BINARIO NO ES LO ÚNICO QUE SE DESPLIEGA (A73) ─────────────────────────────────────────
#
# Las reglas de alerta viven en archivos aparte, se copian por otro camino, y NADA comparaba lo
# que corre contra lo que el repo dice. El 2026-09-02 se midió: 29 reglas cargadas contra 31, y
# las dos que faltaban eran `CadenaDeAlertasFallando` —la que vigila que las alertas se
# entreguen— y una recién escrita. Su guarda de repo pasaba en verde.
#
# El script vive en el repo, y este redespliegue se corre EN EL SERVIDOR (systemctl, /usr/local).
# Si el repo está acá, se corre; si no, se dice qué correr y desde dónde. Un redespliegue que
# calla esto se lee como si hubiera desplegado todo.
VERIFICAR="$(dirname "${BASH_SOURCE[0]}")/verificar-despliegue.sh"
if [[ -x "$VERIFICAR" ]]; then
  echo "─── comparando las reglas de alerta contra el repo ───"
  # Los dos códigos del verificador dicen cosas DISTINTAS y colapsarlos era afirmar de más: con 2
  # («no pude preguntar») el mensaje viejo aseguraba que las reglas NO eran las del repo, cuando lo
  # único cierto es que nadie las miró. Y como `aviso` sólo imprime, este redespliegue terminaba en
  # 0 en los dos casos: un redespliegue que dejó las reglas divergiendo se leía como exitoso.
  "$VERIFICAR"; RC_VERIF=$?
  case "$RC_VERIF" in
    0) ;;
    1) SALIDA=1; aviso "las reglas de alerta que corren NO son las del repo (ver arriba). El binario SÍ quedó desplegado; lo que falta es \`deploy/docker/preparar.sh\` y recargar Prometheus." ;;
    2) SALIDA=1; aviso "NO se pudo verificar el despliegue (ver los «?» de arriba): no es que esté mal, es que nadie lo miró. El binario SÍ quedó desplegado. Resolvé lo que pide cada «?» y volvé a correr \`$VERIFICAR\`." ;;
    *) SALIDA=1; aviso "el verificador terminó con un código inesperado ($RC_VERIF). El binario SÍ quedó desplegado, pero el despliegue quedó SIN verificar." ;;
  esac
else
  aviso "Falta comparar las reglas de alerta contra el repo. Desde la máquina que lo tiene:"
  echo "    MUSUBI_SSH=musubi-server ./deploy/verificar-despliegue.sh"
fi
# ── Retención de los puntos de retorno (A87) ─────────────────────────────────────────────────
#
# Este script CREABA dos archivos en cada corrida y no borraba ninguno: el snapshot
# `pre-redespliegue-*.db` y el binario apartado `musubi.antes-de-*`. El aviso de más abajo decía
# «borralos recién cuando estés seguro», y un paso a mano que depende de que alguien se acuerde no
# se hace: medido el 2026-09-04, **33 snapshots (4,8 GB) y 26 binarios (833 MB)**, el más viejo del
# 28-08 — al lado de respaldos con 14 días de retención.
#
# NO ES SÓLO DISCO. La purga de `musubi-backup` NO los alcanza: su `find` nombra `memory.db.*` y
# `principals.yaml.*`, y ninguno de estos dos matchea. Así que un secreto que la retención de 14
# días debería haber vencido sobrevive acá indefinidamente, en una copia que nadie mira. Es
# exactamente lo que dejó a A81 con dos archivos que ninguna retención habría barrido.
#
# SE ORDENA POR NOMBRE, NUNCA POR FECHA. `cp -a` preserva el mtime del ORIGEN, así que dos binarios
# apartados en corridas distintas de la MISMA versión comparten mtime: medido en el servidor,
# `musubi.antes-de-20260830-103806` y `...-110348` dicen los dos `10:28:24`. Con `ls -t` el desempate
# entre esos dos es arbitrario y se borra uno cualquiera. El sello `YYYYmmdd-HHMMSS` del nombre
# ordena lexicográficamente igual que cronológicamente, y no depende de qué preservó un `cp`.
#
# SE PODA ACÁ Y NO ANTES: mientras el despliegue corre, estos archivos SON la vuelta atrás. Si algo
# murió antes, el script salió por `die` y no llegó hasta acá — que es la dirección segura.
RETENER="${REDESPLIEGUE_RETENER:-5}"
podar_puntos_de_retorno(){ # $1 etiqueta · $2 directorio · $3 patrón · $4 el de ESTA corrida
  local etiqueta="$1" dir="$2" patron="$3" actual="$4"
  local -a hay
  mapfile -t hay < <(find "$dir" -maxdepth 1 -name "$patron" -type f -printf '%f\n' 2>/dev/null | sort)
  local total=${#hay[@]}
  if (( total <= RETENER )); then
    log "$etiqueta: $total en disco, se retienen $RETENER — nada que podar"
    return 0
  fi
  local cuantos=$(( total - RETENER )) n=0 f
  for f in "${hay[@]:0:$cuantos}"; do
    # Guarda de último recurso: con REDESPLIEGUE_RETENER=0 el más nuevo también caería en la lista,
    # y el más nuevo es el punto de retorno de la corrida que acaba de pasar.
    if [[ "$dir/$f" == "$actual" ]]; then
      aviso "$etiqueta: NO se borra el de esta corrida ($f)"
      continue
    fi
    rm -f -- "$dir/$f" && n=$(( n + 1 ))
  done
  ok "$etiqueta: borrados $n, retenidos los $RETENER más nuevos (de $total)"
}

echo
log "podando puntos de retorno viejos (retención $RETENER; se cambia con REDESPLIEGUE_RETENER)"
podar_puntos_de_retorno "snapshots pre-despliegue" "$(dirname "$RESPALDO")"  'pre-redespliegue-*.db' "$RESPALDO"
podar_puntos_de_retorno "binarios apartados"       "$(dirname "$BIN_VIEJO")" 'musubi.antes-de-*'     "$BIN_VIEJO"

# ─────────────────────────────────────────────────────────────────────────────────────────────
# LA RECETA DE VUELTA ATRÁS DEPENDE DE SI ESTA CORRIDA MIGRÓ, Y ANTES NO
#
# Se imprimía UNA sola receta, con el `cp -a $RESPALDO $BASE` incluido siempre. La mayoría de los
# redespliegues NO migran —hoy fue 46 → 46—, y en ese caso restaurar la base es innecesario Y
# destructivo: descarta todo lo que el cerebro escribió desde el despliegue. Medido a los seis
# minutos de la corrida del 2026-09-05, comparando el snapshot contra la base viva:
#
#     tool_invocations  +57      device_commands  +5      screen_sessions  +1
#
# A ~9,5 invocaciones por minuto, una vuelta atrás hecha unas horas más tarde —que es CUÁNDO se
# hacen, no en el minuto siguiente— tira miles de filas de la memoria compartida del equipo, y
# nada avisa porque la línea peligrosa es la que se ve inofensiva.
#
# El guion ya sabe la respuesta: tiene $VERSION_BASE (el esquema del snapshot) y $ESQUEMA (el de
# la base viva). No hacía falta ningún dato nuevo, sólo dejar de imprimir la receta que no es.
#
# El camino AUTOMÁTICO (`volver_atras`) sigue restaurando la base siempre, y ahí está bien: corre
# DENTRO de la ventana del despliegue, donde el delta es de segundos y la migración puede haber
# quedado a medio aplicar. Lo que se separa es el camino a mano, que es el que se usa tarde.#
# ESTÁ EN UNA FUNCIÓN PARA QUE SE PUEDA PROBAR. `deploy/pruebas/receta-de-vuelta-atras.sh` la
# EXTRAE de este archivo —no de una copia— y la corre con las dos combinaciones de esquema; la
# corre `internal/mcp/despliegue_receta_test.go`, así que entra en CI. Una receta de vuelta atrás
# que nadie ejercita es exactamente la clase de instrucción que se descubre estando mal el día que
# hay que usarla, y ése es el peor día.
imprimir_vuelta_atras(){
  echo
  if [[ "$VERSION_BASE" == "$ESQUEMA" ]]; then
    aviso "El punto de retorno queda guardado. Para volver atrás A MANO (esta corrida NO migró: esquema $ESQUEMA en las dos puntas, así que la base NO se toca):"
    echo "    systemctl stop ${SERVICIOS[*]}"
    echo "    cp -a $BIN_VIEJO $DESTINO"
    echo "    systemctl start ${SERVICIOS[*]}"
    echo
    # EL AVISO NO REESCRIBE EL COMANDO PELIGROSO, y eso es deliberado: lo tenía entre backticks
    # «para explicar qué no hacer», y una línea entre backticks en una terminal es una línea lista
    # para copiar. Se dice en palabras. Lo destapó la prueba, que no podía distinguir la receta de
    # su propia advertencia — si una prueba no las distingue, un humano apurado tampoco.
    aviso "NO HAY QUE RESTAURAR LA BASE en este caso, y la receta de arriba a propósito no lo
         incluye: el binario viejo lee el esquema $ESQUEMA igual. Copiar el snapshot encima
         descartaría todo lo que el cerebro escribió desde el despliegue —a ~9 invocaciones de
         tool por minuto, miles de filas unas horas después—. El snapshot queda guardado igual,
         por si hiciera falta comparar."
  else
    aviso "El punto de retorno queda guardado. Esta corrida MIGRÓ ($VERSION_BASE → $ESQUEMA), así que volver atrás el binario NO alcanza. A MANO:"
    echo "    systemctl stop ${SERVICIOS[*]}"
    echo "    cp -a $BIN_VIEJO $DESTINO"
    echo "    cp -a $RESPALDO $BASE && rm -f $BASE-wal $BASE-shm && chown musubi:musubi $BASE"
    echo "    systemctl start ${SERVICIOS[*]}"
    echo
    aviso "LA SEGUNDA LÍNEA TIENE UN COSTO Y HAY QUE SABERLO: restaurar el snapshot descarta lo que
         el cerebro escribió desde el despliegue. Se paga porque el esquema $ESQUEMA no vuelve solo
         a $VERSION_BASE y el binario viejo no sabe leerlo."
  fi
  echo
  aviso "Los DE ESTA CORRIDA quedan: sin ese .db no hay vuelta de una migración. Los anteriores más
         allá de los $RETENER más nuevos ya los podó este script (A87)."
}

imprimir_vuelta_atras

# El exit va DESPUÉS del punto de retorno a propósito: quien corre esto necesita las instrucciones
# de vuelta atrás en pantalla aunque la verificación haya salido mal — sobre todo si salió mal.
exit "$SALIDA"
