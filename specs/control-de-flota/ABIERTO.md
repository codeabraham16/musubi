# Control de flota — registro de lo ABIERTO

> **Nada queda abierto sin dueño.** Cada línea de acá tiene un slice asignado o una razón
> declarada de por qué NO se va a hacer. Si algo se cierra, se borra de esta tabla; si aparece
> algo nuevo, se anota acá el mismo día.
>
> **Cabos abiertos hoy: 25.** Es la cuenta de las filas de la tabla 1, y no se escribe a mano:
> la cruza `TestElEncabezadoNoMienteSobreCuantosCabosHayAbiertos`. Hasta el 2026-09-19 acá decía
> **29**, que era cierto el día que se escribió y dejó de serlo en cuanto se abrieron A124 y A127
> — nadie vuelve a mirar el encabezado. Los números CON FECHA de más abajo no son ese caso: cada
> uno es verdadero para su entrada y se quedan como están.
>
> **Última revisión: 2026-09-10 (auditoría del propio registro, la tercera).** Quedaban entonces
> **29 cabos abiertos**, todos con dueño o razón declarada. Antes de esta revisión la tabla 1
> tenía 48 filas y **22 de ellas declaraban en su propia celda de estado que el cabo ya estaba
> cerrado**: la tabla que contesta «¿qué falta?» sobrestimaba lo pendiente en un 76 %, y dos de
> esas filas —**A99** y **A102**— estaban abiertas de verdad, escondidas detrás de la palabra.
> Las veinte que sí estaban cerradas bajaron enteras a la sección 3. Además: **A116 mandaba
> desplegar el esquema 48 y el repo está en 53** (y la 48 de hoy es otra migración); **A120 seguía
> abierto con el código ya cerrado**; **A92 tenía una celda de estado invisible** que contradecía a
> la visible; **la regla 4 era falsa** y señalaba a otro track mientras los ocho cabos sin registro
> estaban adentro de éste. Se abre **A123**. El detalle está en la sección 3, y desde hoy la regla 1
> tiene guarda: `TestNingunaFilaDeLaTabla1SeDeclaraCerrada`.
>
> **Revisión anterior: 2026-09-02 (auditoría del propio registro, la segunda).** Se le aplicó a este
> archivo la regla que el archivo le exige a los specs, y **no se cumplía en cuatro lugares**.
>
> **(1) A33 se citaba dos veces como decisión pendiente y no tenía fila en ninguna tabla** — justo
> lo que la regla 2 prohíbe. No hubo que adivinar dónde fue a parar: el mismo commit (`defb268`,
> 2026-08-29) borró la fila de A33 y agregó en su lugar la de «cuál de los cinco sistemas de
> monitoreo manda», que hoy es **B20** y lleva su «(era A33)». Las dos citas apuntan ahí.
>
> **(2) Tres números B estaban repetidos**: `B13` nombraba tres decisiones distintas y `B14` dos.
> Un número repetido es peor que uno faltante —«se revisa en B13» dejaba de identificar nada— y
> además es invisible al leer, porque las filas están lejos una de otra. Quedaron **B18**, **B19**
> y **B20**, y cada una dice por qué le tocó ceder el número.
>
> **(3) A70 no tenía entrada de cierre propia.** Su trabajo estaba contado (2026-09-02 bis) pero
> sin el número, y el número vive en **seis archivos de código**: quien seguía la pista desde el
> código no llegaba a ninguna parte. Ahora la entrada lo nombra.
>
> **(4) Las fases del `proposal.md` y las de este registro no coinciden**, y **«fase 3» no existe
> en ningún archivo del repo**. Queda declarado en **B21**, con el mapa entre las dos numeraciones.
>
> Y se anotaron **dos cabos que la auditoría encontró sin registrar**: **A74** (la contraseña de una
> sesión de pantalla queda EN CLARO en `device_commands` — tapada en toda superficie de lectura,
> pero no en la tabla) y **A75** (el eje de consentimiento sólo lo consulta el camino de pantalla:
> `exec` y `shell` no lo miran). Con eso son **17 cabos abiertos**, todos con dueño o razón.
>
> **Y esa misma tarde se anotaron dos más, que salieron de construir el mapa de cobertura**:
> **A76** (los contenedores de una máquina Windows son invisibles para la flota — 11 corriendo en
> `davantis-1` y ninguno reportado, con dos rotos hacía días) y **A77** (dos máquinas del tailnet
> no están enroladas, y una de ellas corría un binario veintitrés versiones atrás sin que nada lo
> dijera). Con eso son **19 cabos abiertos**, todos con dueño o razón declarada.
>
> **2026-09-04 — A85 CERRADO: `pide` sobre una shell no preguntaba nada y el prompt se abría igual.**
>
> `AvisaAlUsuario()` es true para `pide` también —es `nivel >= avisa`—, así que el switch del
> camino de shell, que sólo tenía las dos ramas de `avisa`, mandaba una notificación y abría el
> prompt en el acto. **La persona sentada enfrente recibía un aviso QUE NO PODÍA CONTESTAR
> mientras el operador ya estaba adentro**, y el grado promete lo contrario con todas las letras:
> «tiene que aceptar. Sin respuesta, no hay sesión». En el camino con más autoridad de los tres,
> porque una shell interactiva se saltea cualquier allowlist de comandos.
>
> Ahora hace el flujo de dos llamadas que pantalla ya tenía: la primera registra la sesión en
> `esperando_permiso` **sin tocar SSH**, encola la pregunta y devuelve el id; la segunda entrega el
> prompt si dijeron que sí, o el motivo —de los tres «no», que se arreglan distinto— si no.
> Migración 45, `ResponderConsentimientoDeShell`, y la respuesta del agente se rutea a las dos
> tablas con el MISMO comando `musubi:preguntar`: un segundo comando en el cable habría sido otro
> contrato escrito dos veces, que es lo que este track viene arreglando todo el día.
>
> **LA LECCIÓN NO ES EL ARREGLO, ES POR QUÉ NO SE VEÍA.** Había una guarda que recorría los TRES
> caminos y daba tranquilidad por haber generalizado — pero fijaba `avisa` en las tres filas y
> nunca probaba `pide`. **Generalizaba sobre los CAMINOS y no sobre los GRADOS**, y el agujero
> estaba en el otro eje. Cuando el comportamiento es una matriz, una tabla que cubre UNA de sus dos
> dimensiones se siente igual de completa que una que cubre las dos. La guarda nueva es la matriz.
>
> **Y la matriz encontró otra apenas se escribió**: pantalla en `pide` mandaba el aviso Y la
> pregunta. Preguntar ya es avisar, y el aviso de más es ruido sobre el mismo hecho — que es
> exactamente lo que enseña a apretar «permitir» sin leer. Si lo dejaba, creaba una asimetría nueva
> del mismo tipo que la que estaba cerrando.
>
> **Dos sabotajes míos salieron falsos y los dos enseñaron algo.** Uno mutaba el ESTADO de la
> sesión y la decisión la toma el consentimiento: no cambiaba nada observable, así que el verde era
> correcto y el sabotaje era el equivocado. El otro descubrió que una guarda que yo había escrito
> —descartar las `abriendo` sin consentimiento— era **inalcanzable**: T7 atrapa antes las sesiones
> abiertas. Se sacó en vez de dejarla «por las dudas», porque una guarda que no se puede alcanzar
> con un comentario que dice qué evita es una promesa que nadie puede comprobar, y este repo ya
> pagó una: `cerrarSesionesColgadas`, un nombre que sólo existía en un comentario.
>
> **`exec` tiene el mismo hueco y queda en A86, sin arreglar y a propósito**: las dos salidas son
> decisiones de política —endurecerlo rompe el auto-heal; preguntar por comando pone un diálogo de
> minuto y medio en una sola orden— y la matriz lo deja MEDIDO en vez de supuesto.
>
> Cinco sabotajes en rojo. **19 cabos.**
>
> **2026-09-04 — LA SERIE QUE AGREGUÉ PARA DISTINGUIR «APAGADA» DE «AGENTE CAÍDO» NUNCA LLEGÓ A
> PROMETHEUS, Y LA DI POR BUENA.**
>
> La llamé `musubi_fleet_device_net_up`. El scrape descarta `musubi_fleet_(device|service)_.*` con
> un `metric_relabel_configs` —a propósito: esa familia es telemetría POR MÁQUINA y llega por el
> empuje OTLP, así que la copia del scrape sería duplicación—. La mía no viaja por OTLP: la produce
> el cerebro. Se descartaba entera.
>
> **Y el modo de falla es el peor que hay: todo verde y el eje apagado.** La alerta que la consume
> usa `and on(...)`, y con la serie ausente simplemente no dispara. Sin errores, sin logs, sin nada
> rojo. **Peor todavía fue cómo la verifiqué**: consulté la serie, no estaba, y acepté la ausencia
> como correcta —«sólo se emite para máquinas que no laten, y las cuatro están arriba»—. Esa frase
> es verdadera Y es exactamente como se ve un drop. Una verificación que confirma la hipótesis
> propia con un dato que también es compatible con el fallo no verifica nada.
>
> Lo encontró la otra sesión, con una prueba de andamio que mi propio barrido dejó tirada.
>
> El nombre nuevo es `musubi_fleet_net_up`, y no es un rodeo: **es el nombre honesto**. Esto no lo
> reporta la máquina, lo mide el CEREBRO sobre la máquina, igual que `musubi_fleet_approval_pending`.
>
> **La guarda es de la clase, no del caso**: `seriesSoloDelScrape` declara qué produce el cerebro
> sin copia por OTLP, y la prueba cruza esa lista con el regex REAL del `prometheus.yml` desplegable.
> Y comprueba lo segundo, que es lo que la sostiene: toda serie nombrada en el exportador tiene que
> estar declarada en algún lado —OTLP o sólo-scrape—, porque una lista que se puede quedar vieja
> devuelve el agujero intacto el día que alguien agregue una serie y se olvide.
>
> **Y EN LA MISMA TANDA: EL ARRANQUE DEL AGENTE PISABA LA CONTRASEÑA DE RUSTDESK EN CADA REINICIO.**
>
> Salió de perseguir por qué a gio «se le cambiaba sola» la contraseña. La memoria lo atribuía al
> vencimiento de la sesión, y leyendo el código resultó ser más ancho: el arranque forzaba
> `sesionAbierta.hay = true` «por las dudas» y cerraba. Como ese estado es de PROCESO, un agente
> que arranca no puede saber si su encarnación anterior dejó algo puesto — y suponer que sí
> significa que **TODO arranque acuñaba una contraseña al azar y se la ponía a RustDesk**, hubiera
> habido sesión o no. En `davantis-1`, con quince cortes en diez días, una vez por corte.
>
> El comentario de cabecera mandaba a ver `cerrarSesionesColgadas`, una función que **no existe**:
> era su única aparición en el repo. Un doc que nombra código inexistente hace que nadie vaya a
> mirar lo que sí hay. Ahora la marca vive en disco, al lado del binario y no en `%LOCALAPPDATA%`
> (A71: con `-AlArranque` el agente es SYSTEM y ahí ese directorio es otro), y ante cualquier error
> al leerla se contesta «sí había» — el sesgo tiene que costar una contraseña de sesión, no una
> máquina abierta.
>
> **Un sabotaje mío quedó verde y me enseñó lo mismo otra vez**: la prueba del caso «no se pudo
> mirar» ponía un DIRECTORIO en la ruta, y sobre un directorio `Stat` contesta sin error — así que
> ejercía la rama de al lado. La decisión se extrajo a `marcaSegunStat` para que la rama sea
> alcanzable, porque la ruta sale de `os.Executable()` y en una prueba no se puede mover.
>
> **La mitad que declaré imposible sin medir, la otra sesión la resolvió — y por un camino mejor
> que el que yo había propuesto.** Yo dije que restituir la contraseña exigía saber qué guarda el
> `RustDesk.toml`, porque `rustdesk --password` toma texto plano y el archivo puede guardarlo
> ofuscado; y que esa medición no la podía pedir un par, porque leer ese archivo es ejecutar algo
> en una máquina personal. Las dos cosas eran ciertas y la conclusión igual estaba mal: **no hace
> falta saber el formato**. Se saca una FOTO de las configs antes de aplicar y se compara después
> — así se aprende cuál archivo cambió y cuál era el valor viejo, sea legible u ofuscado, y se
> devuelve tal cual. Lo que yo tomé por un bloqueo era una restricción sobre UN camino, no sobre
> el problema.
>
> Así que A84 nació y murió el mismo día, y mi red de arranque quedó reemplazada por la suya, que
> hace lo mismo y además restituye. Se retiraron mis cuatro pruebas: mantenerlas exigía resucitar
> mi mecanismo al lado del suyo.
>
> Ocho sabotajes, ocho rojos — y de los ocho quedan en pie los dos de la serie descartada, que
> es lo único de esta entrada que sigue siendo mío. **20 cabos.**
>
> **2026-09-04 — WINDOWS CALCULABA EL VEREDICTO CON EL CÓDIGO DE SALIDA Y DESPUÉS LO TIRABA.**
>
> Salió de mirar dos alertas de `davantis-1` que sospeché que eran ruido. **No lo eran**: el parser
> ya filtra por arranque automático y usa `ExitCode`, después de dos rondas de falsas alarmas (16 y
> después 75). La sospecha estaba mal y comprobarla antes de «arreglar» nada fue lo que evitó
> romper una guarda que ya había costado dos correcciones.
>
> Pero al comprobarla apareció otra cosa: **de las cuatro plataformas, Windows era la única que no
> mandaba el detalle**. systemd manda su `Result=`, launchctl su `salida=`, los contenedores su
> estado — y el camino de Windows calculaba `fallado` a partir del `ExitCode` y descartaba el
> número. Misma familia que A83: tres caminos lo hacían y el cuarto no.
>
> **Y es justo donde más falta**, porque los dos códigos frecuentes significan cosas OPUESTAS para
> quien tiene que arreglarlo: `1067` es «arrancó y se murió» y `1077` es «no se intentó arrancarlo
> desde el último arranque» — que en una máquina que viene de quince apagones sucios habla del
> ARRANQUE y no del servicio. Con `fallado` a secas hay que ir a la máquina, y en `davantis-1` ir a
> la máquina es exactamente lo caro.
>
> **El número viaja crudo y la traducción vive en el runbook.** Una tabla de significados
> compilada se queda vieja y miente con cara de dato; en el runbook se corrige sin publicar un
> binario. Y no se publica donde no aporta: un `0` no distingue nada, y en un servicio CORRIENDO el
> código es la cicatriz de una caída anterior de la que ya se recuperó —mostrarlo pondría un número
> alarmante al lado de algo sano—.
>
> Dos sabotajes, dos rojos. **20 cabos.**
>
> **2026-09-04 (madrugada) — `up == 0` DECÍA DOS COSAS DISTINTAS Y MANDABA AL LUGAR EQUIVOCADO.**
>
> Perseguiendo por qué `davantis-1` figuraba caída otra vez, `tailscale ping` contestó en 55 ms:
> **la máquina estaba encendida y lo único muerto era el agente**. El ping común había fallado y no
> probaba nada —Windows bloquea ICMP entrante por default—, así que la primera lectura fue la
> equivocada. Y no es la primera vez: `gio` figuró caída TRES DÍAS respondiendo al ping en 145 ms,
> porque el agente arranca al iniciar sesión y nadie había iniciado sesión.
>
> **El defecto no es del agente: es que la flota no podía distinguir «apagada» de «el agente no
> corre».** Son dos problemas, se arreglan en dos lugares, y `MaquinaCaida` disparaba igual para
> los dos — la alerta mandaba a revisar el hardware de una máquina sana. En medio de una
> investigación de quince cortes de energía, esa confusión cuesta una tarde.
>
> Ahora el cerebro le pregunta al tailnet por las máquinas que NO están latiendo y publica
> `musubi_fleet_device_net_up`. `MaquinaCaida` se partió en dos reglas **mutuamente excluyentes
> por construcción** —`unless` y `and` sobre la misma condición—, así que no hace falta ninguna
> inhibición entre ellas y nunca llegan las dos: `MaquinaCaida` («no late y tampoco la alcanzo») y
> `AgenteCaidoConMaquinaViva` («no late PERO está en la red: no mires el hardware»).
>
> **La serie FALTA cuando no se pudo medir, y ése es el diseño entero.** Un 0 acá afirma «la
> máquina no está en la red», que es lo que manda a alguien a revisar una fuente. Un cerebro sin
> `tailscale`, una máquina que no está en el tailnet, o **dos pares que dicen llamarse igual**
> —misma decisión que A13 tomó para el id de pantalla— no permiten afirmarlo. Con la serie
> ausente, el `unless` no quita nada y `MaquinaCaida` se comporta EXACTAMENTE como antes: el eje
> se apaga solo donde no se puede medir, en vez de callar una alerta.
>
> Tres detalles que no son decoración: se consulta con `status --json` y no con `ping` porque trae
> todos los pares en UNA llamada —a 300 máquinas, un ping por máquina serían 300 forks por tick—;
> se pregunta **sólo por las que no laten**, así que el trabajo es proporcional al problema; y una
> medición vieja NO se emite, porque publicar el último 1 conocido sería fabricar el mismo
> congelamiento que hace que Prometheus no borre la serie de una máquina muerta.
>
> **Y `deploy/diagnostico-cortes-windows.ps1`**, que junta en una corrida lo que hace falta para el
> otro lado del problema: los eventos 41 con TODOS sus campos —`BugcheckCode` y
> `PowerButtonTimestamp` son lo único que separa «corte limpio de energía» de «cuelgue» y de «el
> botón»—, los WHEA, los térmicos, Fast Startup, el pagefile y la tarea del agente. La sección del
> agente va SEGUNDA a propósito: si la máquina está encendida y el agente no corre, no hubo ningún
> corte que investigar.
>
> **Siete sabotajes, siete rojos — y el arnés se equivocó por cuarta vez en la sesión**, ahora de
> una forma nueva: los respaldos se nombraban por `basename`, y `internal/fleet/vidared.go` con
> `internal/mcp/vidared.go` compartieron archivo. La restauración puso el paquete equivocado y los
> cuatro sabotajes siguientes fueron **fallos de compilación leídos como rojos**. Se detectó al
> mirar el árbol, no por la salida. Ahora el arnés nombra por RUTA y distingue «no compila» de «la
> prueba falló», que era la confusión de fondo. **20 cabos.**
>
> **2026-09-04 — LA HERRAMIENTA DE DESPLIEGUE VERIFICABA LA MIGRACIÓN CON UN NÚMERO TIPEADO, Y
> HACÍA SIETE MIGRACIONES QUE NO VERIFICABA NADA.**
>
> `deploy/redesplegar-cerebro.sh` decía `[[ "$ESQUEMA" -ge 37 ]]`, escrito a mano cuando la última
> migración era la 37. Con la 44 esa línea siguió pasando — y también habría pasado con la
> migración cortada a mitad de camino en la 40. **Nadie lo notó porque una comprobación que no
> puede ponerse roja se ve idéntica a una que funciona**, que es el defecto que este repo persigue
> en todos lados menos, hasta hoy, en la herramienta que lo despliega.
>
> Importa ahora y no en abstracto: el próximo despliegue trae DOS migraciones (43 y 44), y el
> esquema es una puerta de una sola dirección — un binario viejo se niega a abrir una base migrada,
> así que la vuelta atrás exige restaurar binario Y base. Ese guion es el que decide si volver.
>
> Ahora el binario dice a qué esquema apunta (`musubi version --esquema`, derivado de la lista de
> migraciones) y el guion compara contra eso, así que se actualiza solo y nadie tiene que
> acordarse. **Se exige IGUALDAD y no `-ge`**: un esquema MAYOR significa que la base la migró un
> binario más nuevo —o sea que ese despliegue es un rollback silencioso— y `applyMigrations` se va
> a negar a abrirla; que eso se vea en el guion, y no como un cerebro que no arranca, ahorra el peor
> diagnóstico posible. Un binario anterior a la bandera no tira abajo el despliegue: lo DECLARA y
> sigue, porque el resto del bloque queda sin verificar y callarlo sería el mismo error otra vez.
>
> **La salida por default de `version` no cambia ni gana un renglón**: el guion la compara entera
> contra la versión que instaló, así que una línea de más habría disparado un rollback automático
> en mitad de un despliegue que salió bien.
>
> **Y una prueba impide que vuelva a quedarse vieja**: falla si alguien compara `$ESQUEMA` contra un
> número, o si el guion deja de preguntarle al binario. Un comentario que diga «acordate de
> actualizar esto» tiene el mismo destino que el número que reemplaza.
>
> **A83 lo está cerrando la otra sesión** —chocamos: lo hicimos los dos en paralelo—, y su versión
> encontró algo que la mía no: `avisarUnaVezPorDevice` estrangulaba por máquina SOLA, así que la
> primera pantalla se comía el presupuesto y los `exec` y las shells de esa máquina no dejaban
> nunca una línea; y el texto decía «se abrió una pantalla» en los tres caminos. Queda con ellos.
>
> Dos sabotajes, dos rojos.
>
> **2026-09-03 (después del cierre) — MIS SIETE SABOTAJES NO ALCANZABAN, Y UNO DE LOS AGUJEROS
> ERA UN CANDADO.**
>
> A los cuatro ojos recién entregados se les corrió una revisión adversaria de cinco dimensiones
> con refutadores. Encontró **seis cosas reales, y las seis se me habían pasado**. La lección no es
> que faltaran pruebas: es que **un sabotaje sólo cubre lo que a uno se le ocurrió sabotear**, y lo
> que no se te ocurre es exactamente lo que no vas a probar.
>
> **El peor: `pide` + cuatro ojos no se abría NUNCA.** La puerta consumía la aprobación —de un solo
> uso— y la llamada seguía hasta `pedirPermisoParaPantalla`, que devuelve «esperando permiso» sin
> abrir nada. La siguiente llamada ya no encontraba aprobación, así que abría otra solicitud, y la
> persona rebotaba entre dos esperas para siempre. **Dos controles correctos por separado que
> juntos dan un candado**, y ninguna de mis doce pruebas los combinaba. Ahora la puerta sólo
> COMPRUEBA y el permiso se gasta en el punto de acuñar —`entregarPantalla` y `AbrirSesionShell`—,
> que es donde ya se sabe que la sesión se abre.
>
> **El oráculo que creí haber tapado seguía abierto.** El mensaje «o no existe, o no podés»
> interpolaba `sol.Capacidad`, que sale VACÍA cuando la solicitud no existe: los dos textos eran
> distinguibles, o sea que probando ids se sabía qué máquinas tienen gente pidiendo entrar. Un
> mensaje único que interpola algo dependiente del caso no es único, y eso hay que probarlo
> COMPARANDO los dos, no leyéndolos.
>
> **Escribí el comentario que explica el error y después lo cometí, en la línea de al lado.**
> `renderAprobaciones` sacaba los proyectos de `vistos` —compuertado— y después le pedía al almacén
> las pendientes del PROYECTO ENTERO. Una credencial con `metrics: ["srv-01"]` recibía el conteo de
> todas las máquinas de ese proyecto. El comentario que dice «reusar `vistos` es lo que evita un
> segundo lugar donde olvidarse la compuerta» estaba tres líneas más arriba.
>
> **Un «no» se podía tapar pidiendo otra vez.** `AprobacionVigenteDe` ordenaba por `creada DESC`,
> o sea que ganaba la fila más nueva. Puede haber dos vivas (la puerta lee y después inserta, sin
> índice único), así que una pendiente posterior escondía una negada. Ahora la precedencia es por
> ESTADO y es fail-closed: negada gana siempre. **No se puso índice único a propósito**: una fila
> vencida sigue diciendo `pendiente` —nadie la marca al vencer—, así que un único bloquearía todas
> las solicitudes futuras después de la primera.
>
> **Una prueba quedaba verde bajo el sabotaje que ella misma declaraba.** Decía cuidar la posición
> de la puerta, y sólo miraba que no viniera contraseña — mover la puerta después de
> `AbrirSesionPantalla` la dejaba pasando igual. Ahora comprueba además que no se haya registrado
> ninguna fila de sesión.
>
> **Y el campo `motivo` no lo escribía nadie.** Estaba en el dominio, en el INSERT, en la lista, y
> ningún camino lo poblaba: la segunda persona decidía a ciegas. Ahora `musubi_fleet_screen` y
> `musubi_fleet_shell` lo aceptan.
>
> **Lo que la revisión señaló y NO es un bug, pero había que decirlo mejor**: cuatro ojos no cubre
> `exec`, y un principal sin `exec_allow` puede correr `bash -c` sobre una máquina marcada — una
> shell con otro nombre y sin segunda persona. El texto decía «`metrics` y `exec` no se tocan», que
> se lee como tranquilidad. Ahora lo dice como la advertencia que es, en la tool y al encenderlo.
>
> **Y cinco caminos existían sin ninguna prueba**, que en este registro cuenta como defecto y no
> como deuda: reanimar una aprobación ya usada (lo impide el `WHERE ... estado = 'pendiente'` de
> `ResolverAprobacion`, que no tenía quien lo ejercitara), el vencimiento a los 30 minutos, la
> rama de la carrera del un-solo-uso, las dos series nuevas de Prometheus, y **apagar el control**
> — que es el camino de la urgencia: una máquina marcada con un solo par de ojos disponible queda
> encerrada, y si `requerir: false` no hiciera nada la única salida sería tocar la base a mano.
>
> **Diecinueve sabotajes en total, diecinueve rojos.** Los siete míos y los doce que hicieron falta
> después de que otro mirara. Y el arnés dejó un sabotaje APLICADO en el árbol por tercera vez en
> la sesión, atrapado por el `cmp` contra el respaldo: la comprobación de restauración ya se pagó
> sola.
>
> **2026-09-03 (cierre de la Ola 2) — CUATRO OJOS, EL TERCER EJE.**
>
> Ya había dos ejes y contestaban preguntas distintas: las capacidades dicen QUIÉN puede entrar, y
> el consentimiento QUÉ SE LE DEBE a quien está usando la máquina. Faltaba la tercera, que ninguno
> de los dos puede expresar: **CUÁNTAS PERSONAS hacen falta**. Con capacidades sólo se puede quitar
> el acceso, que no es lo mismo que exigir compañía; y el consentimiento protege a quien está
> SENTADO en la máquina — que en un servidor de producción no es nadie, justo donde más hace falta.
> Una shell interactiva se saltea cualquier allowlist de comandos, así que una sola persona con
> `shell` sobre producción podía hacer cualquier cosa y la bitácora lo contaba DESPUÉS.
>
> **Me aparté del plan en un punto.** Decía marcar las máquinas con una etiqueta reservada. Las
> etiquetas de este dominio son texto libre, **no se validan**, y **sólo se escriben al enrolar**.
> Las dos cosas lo descalifican: `cuatro_ojos` en vez de `cuatro-ojos` apagaría el control en
> silencio —la configuración que parece puesta y no lo está, que es el modo de falla que este
> dominio persigue desde A57—, y marcar una máquina como sensible es algo que se aprende DESPUÉS
> de enrolarla: con etiquetas habría que revocarla y volver a instalarle el agente, o sea ir a la
> máquina, para encender un control que se quiere encender justo cuando ya no se puede ir. Es un
> campo propio con su tool de administrador, igual que el consentimiento.
>
> **Quien aprueba necesita la MISMA capacidad, no `admin`.** Pedir `admin` está mal por los dos
> lados: de más, porque obliga a que un administrador esté disponible para cada sesión y un
> control que hay que esperar se termina desactivando «mientras tanto»; y de menos, porque
> administrar la flota no es saber si ESTA sesión corresponde. La barra correcta es «podría
> haberlo hecho por su cuenta»: aprobar no le concede nada que no tuviera, y lo único que se
> agrega es que sean dos.
>
> **Tres decisiones que parecen de más y son el control:**
>
> **El un-solo-uso lo garantiza el `WHERE` del UPDATE**, no el llamador. Comprobar el estado en Go
> y actualizar después deja la ventana clásica —dos sesiones leen «concedida» y las dos abren— y
> esa ventana no se ve en ninguna prueba secuencial. Un permiso reusable no es cuatro ojos: es una
> llave que la segunda persona entregó una vez y que después abre siempre.
>
> **Un «no» vale hasta que vence.** Si volver a pedir en el acto funcionara, el control se
> degradaría a «pedir hasta que alguien diga que sí», que es exactamente cómo el cansancio vence a
> los cuatro ojos en cualquier organización.
>
> **La aprobación acota por capacidad Y por solicitante.** Avalar que alguien MIRE una pantalla no
> es avalar que abra una shell — sin el filtro, el permiso más barato de conseguir habilitaría el
> más caro.
>
> **Y el orden en la fila importa más que el código.** La puerta va DESPUÉS del veto del dueño
> (`prohibido` no necesita a nadie para decidir, y pedirle a un segundo operador que apruebe algo
> que igual no se abre es hacerle perder el tiempo y contarle que alguien lo intentó), DESPUÉS de
> T7 en la shell (volver a tu propia sesión abierta no es abrir una sesión, y cobrarle una
> aprobación de un solo uso dejaría a quien perdió su terminal buscando a alguien para recuperar
> el prompt que ya tenía), y ANTES de los avisos: si el aviso fuera primero, la persona sentada en
> la máquina recibiría «alguien está por entrar» y no entraría nadie durante media hora. Por eso
> la tabla de consentimiento quedó partida en dos mitades en los dos caminos.
>
> **La aprobación NO VIAJA, y eso tenía que tener alerta.** Nadie recibe una notificación —mandarla
> exigiría saber a quién, y eso es una consulta sobre `principals.yaml` que este track no
> invierte—, así que una solicitud que nadie mira vence sola y el control se degrada a una
> negación con demora, que es peor que no tenerlo porque parece que anda. Van dos series
> (`musubi_fleet_approval_pending` y `..._wait_seconds`) y `AprobacionDeCuatroOjosSinAtender`, que
> **no lleva `for:`** porque la serie ya mide una duración: un `for:` mediría el tiempo dos veces.
> Las series llevan **sólo `project`** —ni la máquina, ni quién pidió—: un scrape lo lee cualquiera
> que llegue al endpoint, y «fulano quiere entrar al servidor de pagos» no tiene por qué estar ahí.
>
> **Siete sabotajes, siete rojos**, y el arnés se equivocó primero: la primera corrida dio verde en
> los dos primeros porque el `head -3` leía paquetes SIN pruebas («ok … no tests to run») en vez
> del resultado. Se rehízo comprobando el sabotaje contra el respaldo con `cmp`. Y el timeout dejó
> uno APLICADO en el árbol —lo mismo que ya había pasado con un archivo nuevo—, así que la
> restauración se verifica ahora en vez de asumirse.
>
> **Y buscando dónde poner la puerta apareció un cabo que no era mío: A83.** `avisa` sobre una
> shell no le avisa a nadie. El camino de exec y el de pantalla encolan el aviso al usuario; la
> shell sólo deja constancia en el log cuando la máquina NO sabe notificar, y no hace nada cuando
> sí sabe. Está al revés, y es el camino con más autoridad de los tres. **21 cabos.**
>
> **2026-09-03 (última) — A31 SE RESUELVE SIN COMPRAR NADA, y el motivo no es que hayamos
> encontrado un atajo: es que la premisa del cabo estaba mal.**
>
> gio dijo que no puede pagar el certificado. Antes de buscar un rodeo se miró qué compraba, y la
> primera columna de A31 se contradice con su propia medición. Dice que NordVPN «bloquea la salida
> de ejecutables sin firma». La prueba limpia del 2026-08-27 dice otra cosa: el MISMO binario,
> **sin firmar en los dos casos**, falló como `musubi-nuevo.exe` y latió como `musubi.exe`. Si la
> firma fuera el discriminante los dos habrían fallado igual — la firma era idéntica: ninguna. El
> discriminante es la RUTA. **Ningún certificado, pago o propio, mueve una lista blanca por ruta**,
> así que los ~USD 10/mes nunca iban a arreglar `kernelos-pc` ni `davantis-1`. La medición estaba
> escrita desde hace una semana debajo de la frase que refuta; nadie la leyó contra ella.
>
> **Lo que un certificado sí compra es una identidad de EDITOR estable**, y eso sí hace falta: el
> sha256 de un release cambia en cada versión y el editor no, así que una regla de AppLocker/WDAC o
> una excepción de Defender se escriben una vez y sobreviven a los autoupdates por anillos. Sin
> firma hay que reautorizar hash por hash, en cada máquina, en cada release — que es justamente lo
> que la Ola 3 no puede pagar en trabajo.
>
> **Y esa identidad, dentro de una flota propia, es gratis**: las máquinas se enrolan a mano y con
> administrador, y en ese mismo acto se les puede decir en quién confiar. Es PKI interna, lo que
> hace cualquier empresa. `deploy/firmar-windows.sh` crea el certificado y firma el `.exe`;
> `deploy/confiar-editor-windows.ps1` lo instala del otro lado.
>
> **El guion que instala DESCONFÍA del certificado que le dan**, y no por simetría: lo que se le
> pide a esa máquina es meter algo en su almacén RAÍZ, y un certificado ahí avala todo lo que la
> máquina verifique. Si además fuera una CA, quien tenga su clave emite certificados para lo que
> quiera —el TLS de cualquier sitio incluido— y la máquina se los cree. Así que exige
> `CA:FALSE` y un EKU acotado a firmar código, **puestos por un guion y comprobados por el otro**.
>
> **Y ahí apareció una valla que fallaba abierta.** La comprobación de CA leía
> `$ext.CertificateAuthority` sobre lo que devolvía la colección de extensiones — que sólo entrega
> objetos TIPADOS para los OID que .NET conoce. Con una extensión genérica esa propiedad es `$null`,
> el `if` no dispara, **y una CA entraba derecho a la raíz**. Ahora se reparsea a mano antes de
> preguntar. Una valla que se calla cuando no entiende la entrada no es una valla.
>
> **La otra guarda es de orden, y evita un fallo que no dice su causa**: Authenticode cambia los
> bytes del `.exe`, así que firmar DESPUÉS de armar el manifiesto ed25519 lo invalida en silencio y
> `musubi update` falla con «hash mismatch», que no menciona ni firma ni orden. El guion aborta si
> ve un `manifest.json` ya armado al lado.
>
> **Lo que sigue costando plata es UN caso y sólo uno: una máquina que no administramos** —o sea,
> vender a un cliente—, porque ahí no se puede instalar el certificado y no hay sustituto gratis.
> Cuando llegue ese día lo paga el contrato. **A31 deja de ser una decisión de gio y pasa a ser
> una medición pendiente**, gratis: `Apply()` ya reemplaza el binario EN LA MISMA RUTA
> (`internal/selfupdate/updater.go`), así que la excepción por ruta debería sobrevivir a una
> autoactualización — falta correrlo en `kernelos-pc`, que es la única máquina que puede responderlo.
>
> **Lo que NO pude probar**: la firma en sí. `osslsigncode` no está instalado y ponerlo pide `sudo`.
> Las seis guardas del guion están corridas y en rojo cada una; el viaje de ida y vuelta de firmar
> y verificar, no. Queda declarado acá en vez de darse por hecho.
>
> **Sigue en 20 cabos.**
>
> **2026-09-03 (madrugada) — OLA 2, la parte que no necesita comprar nada.**
>
> **Rotación del token de un dispositivo, en caliente.** Rotar era revocar + enrolar + ir a la
> máquina; ahora los dos tokens valen hasta que el agente late con el nuevo. El solapamiento no es
> laxitud: el agente se entera del token nuevo en la RESPUESTA de un latido, o sea después de
> haber usado el viejo.
>
> **CORRECCIÓN, mismo día:** cuando se escribió lo de arriba el arco NO existía de punta a punta, y
> la frase «hasta que el agente late con el nuevo» describía algo que no podía pasar. El cerebro
> mandaba `token_nuevo` en la respuesta del latido y el struct con el que el agente la decodifica
> tenía sólo `muestra` y `comandos`: `encoding/json` descarta lo desconocido **en silencio**, así
> que no había error ni log. Toda rotación vencía y se abandonaba. Nada peligroso —el token viejo
> seguía valiendo, que es justamente para lo que se eligió abandonar en vez de fail-closed— pero la
> herramienta devolvía éxito y no rotaba nada, y una auditoría de rotación demostrable habría
> demostrado lo contrario. Cerrado ahora con la mitad del agente; el detalle está abajo. Dos decisiones que valen más que la función: **el token nuevo vive en
> memoria del cerebro y no en la base** —en reposo hay hashes, y un volcado no puede ser un
> llavero, que es lo que costó A74—, y **una rotación vencida se ABANDONA**, al revés de lo que
> decía el plan: rotar es higiene, y hacerla fail-closed le pone el costo de la emergencia a la
> rutina. Para la emergencia está revocar, que es instantáneo.
>
> **El canal de actualización verifica procedencia, no sólo integridad.** El `.sha256` lo publica
> quien publica el binario: verificarlo dice que el archivo llegó entero, no que sea nuestro. Y
> acá el mismo binario es el cerebro y el agente, así que un release comprometido no entrega una
> máquina, entrega la flota. Ahora el manifiesto va firmado con ed25519, la clave pública embebida
> y la privada fuera de línea; **primero la firma y después el hash**, porque al revés el hash
> verifica la integridad de un dato cuya procedencia todavía no se estableció.
>
> **Y la prueba de punta a punta encontró un bug que ninguna unitaria habría visto**: firmé con la
> clave privada apoyada en el directorio del release y el manifiesto salió con `priv.key` adentro.
> El guion hasheaba todo lo que hubiera ahí. Ahora firma una lista blanca y **aborta** si ve algo
> con pinta de secreto — saltearlo en silencio dejaría a alguien firmando con la clave al lado sin
> enterarse nunca.
>
> **2026-09-03 (tarde) — LA MITAD DEL AGENTE DE LA ROTACIÓN, y el archivo que dejó de ser un token.**
>
> El agente lee `token_nuevo`, lo guarda y lo estrena. Lo que costó pensar no fue eso: fue que
> **ningún orden de dos pasos evita el apagón**. El cerebro mata el viejo al completar la rotación,
> y hay dos instantes en los que un corte deja la máquina presentando algo que el cerebro no
> conoce — guardar el nuevo y morir antes de estrenarlo (vence, se abandona, y el nuevo ya no
> existe del otro lado), o recibir el 200 y morir antes de anotarlo (el viejo acaba de morir).
> Reordenar sólo elige cuál de las dos ventanas se corre.
>
> Así que **el archivo dejó de guardar un token y guarda los que la máquina puede presentar, en
> orden**: el nuevo se APENDEA, al primer 200 el archivo se colapsa al que sirvió, y al arrancar se
> prueban en orden. Las dos ventanas quedan cubiertas por el mismo mecanismo, y la segunda se
> recupera **sin visita**: arranca con el viejo, 401, prueba el nuevo, 200. Un archivo de una línea
> —lo que hay hoy en todas las máquinas— es un llavero válido, así que no hay migración.
>
> El kill-switch no se afloja: revocar borra los dos hashes, los dos dan 401 y el agente se
> detiene como siempre (B5). Es un intento por token que el archivo YA tenía, nunca un reintento
> del mismo contra el lockout.
>
> **El append no usa el reemplazo atómico de siempre, y es a propósito.** Un temporal + rename crea
> una entrada de DIRECTORIO nueva, que no es durable sin un fsync del directorio — no disponible en
> Windows, que es justo donde importa: la máquina que va a rotar lleva 14 cortes con
> `BugcheckCode=0`, o sea sin apagado ordenado. Apendear no toca el directorio (el archivo ya
> existe) y con fsync del archivo alcanza en las dos plataformas. Y un append roto es inofensivo:
> deja una línea truncada que da 401 y se pasa a la siguiente, sin tocar las que estaban. Un rename
> roto se lleva el archivo entero. El colapso sí usa rename, porque ahí perder la escritura cuesta
> un 401 de más y nada más.
>
> **Y el token salió del entorno del proceso.** El unit hacía
> `MUSUBI_DEVICE_TOKEN=$(cat .../token) exec musubi agent`, y el lanzador de Windows un `set /p`:
> las dos cosas dejaban la credencial en `/proc/<pid>/environ` —legible por cualquier proceso del
> mismo usuario— y las dos la leían UNA sola vez, que es la otra razón por la que no se podía
> rotar sin reiniciar. Ahora entra la RUTA y el agente lee el archivo.
>
> **De paso se cerró una divergencia que este repo ya había nombrado y no había arreglado.** El
> comentario de `agente-windows.ps1` decía que su prueba de latido «probaba un camino distinto del
> que la tarea iba a usar, y por eso daba verde sobre una instalación muerta»; se había arreglado la
> consecuencia (el ACL que dejaba a SYSTEM afuera) y la causa seguía ahí — la prueba pasaba el
> token por variable, así que nunca abría el archivo ni su ACL. Ahora lo abre. Queda declarado lo
> que sigue sin cubrir: con `-AlArranque` la tarea corre como SYSTEM y la prueba como el usuario,
> así que demuestra que lo lee quien instala, no SYSTEM.
>
> Siete pruebas, cada una con su sabotaje en rojo. Dos sabotajes hubo que rehacerlos: uno no
> compilaba —y un sabotaje que no compila no prueba nada— y el otro reveló que **ninguna de las
> seis primeras atrapaba el defecto original**: todas ejercitaban el llavero en aislamiento y
> quitar el campo del struct las dejaba todas en verde. La séptima va por el decode HTTP.
>
> Sigue en **20 cabos**. Lo que falta de la Ola 2 son las dos cosas que dependen de gio: el
> certificado de firma de código (A31) y la decisión de OIDC (construir contra proxy).
>
> > **2026-09-03 (noche) — OLA 1 ARRANCADA: lo que no necesita ninguna decisión, hecho.**
>
> **Los 19 joins llevan `project`.** Con un solo tenant `on(device)` se comporta igual, y por eso
> el error era invisible: el día que dos clientes tengan cada uno un `srv-01`, Prometheus descarta
> la regla ENTERA por emparejamiento muchos-con-muchos y `MaquinaCaida` deja de vigilar a toda la
> flota, en silencio. Lo mismo en el `group_by` y las inhibiciones de Alertmanager, donde falla
> distinto: sin `project`, un `resolved` de un cliente cierra el aviso del otro.
>
> **La ventana de mantenimiento, como hecho del dominio.** Es la pieza que un `silence` no puede
> dar: las políticas no leen alertas, leen la muestra y actúan solas, así que un reinicio
> planificado disparaba el auto-heal en mitad del mantenimiento con el aviso ya silenciado. Techo
> duro de 24 h —una ventana olvidada es una máquina ciega con el panel en verde—, append-only,
> serie propia, guarda en 16 reglas, `MantenimientoEterno` y su tool compuertada por `metrics`.
>
> **`service.trusted_proxies`**, para que detrás de un proxy cinco tokens malos dejen de bloquear a
> la célula entera — leyendo `X-Forwarded-For` sólo desde orígenes declarados y de derecha a
> izquierda, que es lo que resiste a un cliente que falsifica el header.
>
> **Y las recording rules del SLA**, con el peor equipo de cada cliente y una serie de HUECO: un
> reporte que no distingue «100 % disponible» de «no medimos» no es un reporte.
>
> **Cuatro agujeros los encontró el sabotaje**, y dos eran de las guardas que más importaban: la
> tool de mantenimiento sin exigir `metrics` (declarar una ventana sobre una máquina ajena es
> apagarle el monitoreo a otro) y el salteo del scheduler sin custodiar (las pruebas miraban el
> almacén, y el almacén puede estar perfecto mientras `aplicarPoliticas` lo ignora). Los otros
> dos: la prueba de tenant no distinguía las dos direcciones de recorrido del `X-Forwarded-For`
> hasta que se le puso el caso del header FALSIFICADO, que es el ataque; y un sabotaje que no
> compilaba, que no cuenta como rojo.
>
> **Sigue en 20 cabos.**
>
> > **2026-09-03 (cierre) — A75 CERRADO ENTERO, por decisión de gio.** Faltaba qué hace `avisa`
> sobre un `exec`, con tres opciones anotadas. Se eligió **avisar con estrangulador**: el primer
> comando de una tanda avisa a quien está sentado adelante, y los siguientes no repiten, con una
> ventana de una hora por máquina. El motivo es el modo de falla de las otras dos. «Avisar
> siempre» convierte el aviso en ruido —veinte ventanitas seguidas es exactamente cómo se le
> enseña a alguien a poner `libre` en todas sus máquinas, y el eje entero se apaga solo sin que
> nadie escriba que lo apagó—. «No avisar nunca» deja al eje mintiendo en el camino que puede MÁS
> que la pantalla. La unidad honesta de este aviso no es el comando: es la sesión de trabajo, y la
> ventana es lo más cerca de eso sin inventarle al exec un concepto de sesión que no tiene. La
> ventana vive en memoria del cerebro a propósito: si se reinicia, el próximo exec vuelve a
> avisar — el sesgo del error es avisar de más, nunca de menos, y la alternativa era una escritura
> por comando en el camino que esta misma ola acaba de bajar a una por latido. **20 cabos.**
>
> > **2026-09-03 (noche) — OLA 0 COMPLETA.** Los siete cambios entregados, cada uno con su prueba de
> sabotaje corrida de verdad. Lo que se cerró: el consentimiento en `exec` y `shell` (A75, mitad),
> el techo del export por proyecto con su serie `musubi_fleet_export_truncated` y su alerta, el
> backoff con jitter y desfase de arranque, `expires:` en `principals.yaml`, `strict_tenancy` en el
> instalador, el TLS con `ServerName` para verificar contra el nombre discando la IP, la sección de
> flota del modelo de amenazas, y el banco de carga.
>
> **Y el banco dio los primeros números medidos del plan**, que hasta hoy eran proyecciones. Estado
> estacionario, 300 agentes: **escrituras por latido 3,20 → 1,16**, lecturas 2,00 → 1,00, **p99 de
> 48,5 ms a 31,1 ms**, 74,8 latidos/s. El criterio de salida pedía p99 < 200 ms y ≤ 1 transacción
> de escritura por latido: los dos se cumplen.
>
> **Tres agujeros los encontró el sabotaje y no la revisión**, y los tres tienen la misma forma —un
> instrumento que no puede ponerse rojo se ve idéntico a uno que funciona—: (1) la prueba del
> desfase de arranque medía el reloj de pared contra un umbral de 150 ms y el arranque del agente
> gasta ~2,4 s, así que se cumplía sola; (2) la prueba del techo por proyecto nombraba los
> proyectos «chico» y «grande» y, como se barren ordenados, el chico entraba primero y sobrevivía
> igual con un techo global; (3) el espía del banco contaba llamadas por NOMBRE de método y no
> envolvía la combinada nueva, así que reportaba 1,20 escrituras donde había 2,20 — el número que
> el banco existe para dar, mal y con pinta de mejora.
>
> **Y un merge que casi borra la autorización de flota entera**: la rama de `expires` que produjo
> un agente estaba basada en `5dc0a97`, de otro track, y su `Principal` no tenía `Fleet` ni
> `ExecAllow`. El conflicto lo hizo visible y se rehízo a mano sobre la base correcta. La causa fue
> una instrucción mía que le decía al agente que continuara una rama existente, y la rama existente
> era huérfana de una corrida anterior que había muerto.
>
> **A82 anotado**: la herramienta de despliegue documentada rompe el despliegue.
>
> > **2026-09-03 (tarde) — arranca la Ola 0 del plan «De Cuatro a Dos Mil», y con ella se cierran
> dos cabos viejos.**
>
> **A74 cerrado** (por la otra sesión, `aa92edb`): la contraseña de pantalla se tapa en la MISMA
> transacción que entrega el comando, y en **dos** puntos, no uno — `taparArgvConSecreto` en el
> lazo que marca `entregado`, y `taparPantallasPendientesVencidas` antes del UPDATE de
> vencimiento, porque una pantalla que vence SIN entregarse nunca pasaba por el primero y se
> quedaba con el secreto para siempre. Es el mismo modo de falla que A78: dos mitades de una
> condición que se contradicen en silencio. Acotado por `argv[0]` exacto: de las operaciones
> internas sólo pantalla lleva secreto, y tapar avisar/preguntar borraría el texto que se le
> mostró al usuario, que es justo lo que la cronología necesita. **Queda A81**, el residuo: una
> sola fila vieja, medida.
>
> **A75 reducido a su mitad decidible**: `prohibido` ahora cierra también `exec` y `shell`, y
> `shell` recibe la tabla entera. Lo que queda abierto es qué hace `avisa` sobre un exec, que es
> decisión de gio y está escrito en el código además de acá.
>
> **Y una prueba que era hueca, cazada por su propio sabotaje**: la guarda del escalonamiento de
> arranque medía el reloj de pared con un umbral de 150 ms, y el arranque del agente gasta ~2,4 s
> antes del primer latido — así que el umbral se cumplía solo. Con el sabotaje puesto la prueba
> pasaba EN VERDE. Se reescribió sobre un seam que mira la espera que se PIDE en vez de la que se
> sufre. **Tres de cuatro sabotajes se ponían rojos; el cuarto no, y una guarda que no puede
> ponerse roja se ve idéntica a una que funciona.**
>
> Con eso son **20 cabos**: se cerraron A74 y A75-como-bug, y entraron A81 y la mitad de A75 que
> es decisión. Con A82 son **21**.
>
> > **2026-09-03 — se cerró A78 y se abrió A79, y los dos salieron del mismo cuelgue.**
>
> **A78 cerrado**: el inventario vacío ya no deja muda a la máquina. El arreglo tiene tres partes
> porque el agujero tenía tres, y ninguna sola alcanzaba. (a) `serviciosDelLatido` devuelve ahora
> *qué* mandar, *si* hay que mandarlo y *con qué* sellarlo — un solo valor de retorno no podía
> distinguir «no hay novedad» de «la novedad es que acá no corre nada». (b) El sello pasó al único
> punto donde consta que el cerebro se llevó la lista: sellar al armarla es creerle al remitente en
> vez de al receptor. (c) **Y del otro lado el cerebro hacía lo mismo**: `len(reportes) == 0`
> confundía «no vino el bloque» con «vino vacío», así que el `[]` recién arreglado se habría caído
> en un pozo. Ahora `nil` es ausencia y `[]` es una afirmación que **poda** —respetando siempre lo
> declarado a mano—, y una máquina que dice que no corre nada cae en `MaquinaSinInventario` a los
> 15 minutos en vez de mostrar servicios fantasma para siempre.
>
> **Dos de las cinco pruebas nuevas las escribió el sabotaje, no yo.** Con `vacioAfirma := true`
> fijo todo seguía en verde: faltaba el tramo del lote roto —reportes que llegaron y se quedaron
> sin ningún nombre válido, que es la tercera manera de llegar a la poda con la lista vacía y la
> única que sigue siendo un accidente—. Y un comentario mío afirmaba que `NOT IN ()` es SQL
> inválido; el sabotaje lo desmintió (SQLite lo acepta) y el comentario dice ahora lo que es
> verdad y por qué la rama se escribe igual.
>
> **A79 abierto**: trece reinicios duros en diez días que la flota vio y no contó. La alerta que
> los cuenta ya está —y la primera que escribí no servía: `resets(uptime[24h]) >= 2` no habría
> disparado ni una vez sobre los datos reales, y sólo se supo porque se midió antes de desplegar.
> Queda abierta la CAUSA, que no es de software. Ver la fila.
>
> **Y A80, que lo encontró el mapa de cobertura al estrenar la regla nueva**: `altura-db` era su
> único hueco, y la razón no era estructural. Empuja su propia muestra con un guion que no llena
> `uptime_seg`, y un empujador con campos faltantes se ve idéntico a una plataforma que no los
> tiene. Con eso son **20 cabos**, todos con dueño o razón declarada.
>
> Revisión anterior: **2026-09-02 (auditoría del propio registro, la segunda).**
>
> **Y esa misma tarde, uno más: A78**, encontrado leyendo el código mientras se perseguía por qué
> `davantis-1` llevaba 129 minutos sin reportar servicios. Un inventario VACÍO deja a la máquina
> muda para siempre mientras el agente cree que reportó — las dos mitades de la condición se
> contradicen en silencio. **No quedó probado que fuera la causa de ese caso** (la máquina se cayó
> entera antes de poder medirlo), y se anota como lo que es: un modo de falla del código. Con eso
> son **20 cabos**.
>
> **Y a las 11:48 se cerró A69 por decisión de gio**: su PC volvió al servidor público de
> RustDesk, que era la opción (c) de las tres anotadas. Quedan **19** — y el 2026-09-03, con A78
> cerrado y A79 y A80 abiertos, quedan **20**.
>
> **Y la regla 2 sumó dos guardas**, porque estas tres cosas se rompieron a mano y a mano se iban a
> volver a romper: en `internal/mcp/specs_sin_cabos_test.go`, un número repetido en las tablas rompe
> la suite, y un cabo VIVO que apunte a un número que el registro no define en ningún lado, también.
>
> Revisión anterior del mismo día: se cerraron **A68** (un agente atrasado ya avisa) y **A73**
> (el repo y producción se comparan, a pedido y desatendido). Con eso **no queda ningún cabo sin
> dueño ni sin una razón declarada**: los 15 que quedaban abiertos tenían slice, operador, o una
> decisión de gio anotada. **A72 se cerró el mismo día**: el disco de `davantis-1`
> pasó de 6,8 % a 20,1 % libre.
>
> Revisión anterior: **2026-08-29**, tras una tanda larga: **A44** (políticas sobre la salud de un
> servicio), los **seis cabos de la misma familia** —A38, A39, A49, A50, A51, A52: código cuyo modo
> de falla no se veía desde ninguna prueba—, **A54** (el agente declara lo que va a tocar y el
> despliegue lo verifica) y **A45 + A53** (`go test -race ./...` vuelve a terminar: 8m12s contra
> «nunca en 30 minutos»). Se cerraron además **A56** (verificado en producción) y **A22 → B13**
> (gio despriorizó el watchdog externo, y una decisión tomada no puede seguir figurando como
> pendiente).
>
> **2026-08-29 (cierre del día)**: cerrados además **A56**, **A57**, **A58** y la **fase 4** entera, y abierta
> la **fase 5** con sus dos primeros slices (**S13 · la cronología** y **S14 · el cruce con la memoria**), que dejó **A59**, **A60** y **A61** anotados el mismo día.
> Quedan **15 cabos**, y **ninguno sin dueño o sin una razón declarada de por qué no se hace**.
>
> **A59 se abrió y se cerró el mismo día**: la columna `origen` (migración 41) hace que la cronología
> pueda decir qué disparó una regla y qué pidió una persona.
>
> **La regla 2 de abajo ya no depende de que alguien se acuerde**: la verifica
> `TestNingunCaboDeFlotaSeQuedaSinRegistro`. Un cabo nuevo sin número de registro rompe la suite.

---

## 1 · Con slice asignado (se va a hacer)

| # | Qué falta | Por qué no está | Slice |
|---|---|---|---|
| A1 | **CPU y memoria en macOS** | Viven detrás de **mach** (`host_processor_info`, `host_statistics64`), no de sysctl. Sin cgo hay que armar el mensaje IPC a mano: mucho código delicado, y una superficie fea en el proceso que corre en todas las máquinas. Hoy macOS mide disco, carga, uptime y CPUs. | **S4c** |
| A3 | **Verificación en hardware real de ~~Windows~~/macOS** | Los colectores **cross-compilan y su aritmética está probada** (`cpudelta_test.go`, `sysctlparse_test.go`), pero **nadie los corrió en un Mac ni en un Windows de verdad**. La capa de syscalls está sin ejercitar. **WINDOWS: VERIFICADO (2026-08-27)** — el agente corre en `kernelos-pc` (Windows 11, 8 núcleos, 34 GB) y el colector mide CPU 12,8 %, memoria 46,7 %, disco 91,4 % y swap 28,8 % correctamente. Los dos `None` que devuelve son los huecos ya declarados y no fallas: `load1` **no existe** en Windows, y `temp_c` es **A2**. **macOS sigue bloqueado**: gio no tiene Mac por ahora. | **S4c** |
| A30 | **No hay Tier B para Windows** | El camino sin agente —que el cerebro sondee por SSH— lee `/proc`, que Windows no tiene. Así que **la única forma de medir un Windows es instalarle el agente**, con todo lo que eso arrastra: un binario sin firmar que los VPN con filtrado por proceso bloquean (medido: NordVPN devuelve `WSAEACCES` mientras `curl.exe` al mismo host y puerto da HTTP 200). Con Tier B para Windows nada de eso haría falta. Requiere un colector que hable WMI o PowerShell remoto sobre SSH. | **S7c** |
| A31 | **El binario de Windows no está firmado** | NordVPN —y cualquier EDR con filtrado por reputación— bloquea la salida de ejecutables sin firma, y el síntoma (`WSAEACCES`) no menciona ni firma ni antivirus: `curl.exe` da HTTP 200 y el binario da `WSAEACCES` al mismo host y puerto. Se sortea con una excepción de *split tunneling* **por ruta**, que se rompe si el binario se mueve. **PRUEBA LIMPIA (2026-08-27)**: el MISMO binario, en la MISMA máquina, dio `WSAEACCES` como `musubi-nuevo.exe` y latió sin problema medio minuto después como `musubi.exe` — la excepción de NordVPN es por RUTA, y eso quedó medido en vez de deducido. **ALCANCE MEDIDO: hoy afecta a UNA máquina** (`kernelos-pc`, la única con NordVPN, confirmado por gio 2026-08-27); en el resto el agente conecta sin nada. Por eso NO es urgente y NO justifica todavía el costo de un certificado. **Se revisa si aparece una segunda máquina con filtrado por proceso, o si se despliega fuera de la red propia** — ahí el certificado deja de ser un lujo. **2026-09-01 — LA MEDICIÓN QUE ANTES VIVÍA EN LA COLUMNA «Slice», PLEGADA ACÁ:** **YA NO CUESTA PLATA — ver abajo.** **Medido de nuevo el 2026-09-01, y el alcance es mayor de lo que decía esta nota**: desde `davantis-1`, PowerShell **no alcanza ni el puerto del cerebro** (`7717 = False`) mientras el agente le late cada 30 s. O sea que la autorización es **por ARCHIVO**, no por aplicación ni por carpeta: en esa máquina lo único que habla con el tailnet es `musubi.exe` en su ruta exacta, más RustDesk desde que se excluyó. La consecuencia operativa es concreta: **toda administración remota que no sea el propio agente está cortada ahí** —no se puede descargar un archivo, ni sondear un puerto, ni probar conectividad— y cualquier medición hecha con PowerShell sobre esa máquina mide otra cosa. Costó dos diagnósticos equivocados el mismo día. `gio`, sin VPN, se actualizó entera por el canal de comandos en 40 segundos. **2026-09-03 — LA PRIMERA COLUMNA DE ESTA FILA ESTÁ REFUTADA POR SU PROPIA MEDICIÓN.** Dice que NordVPN «bloquea la salida de ejecutables sin firma»; la prueba limpia del 2026-08-27 muestra el MISMO binario, **sin firmar en los dos casos**, fallando como `musubi-nuevo.exe` y latiendo como `musubi.exe`. Si la firma fuera el discriminante los dos habrían fallado igual. Es una lista blanca **por ruta**, y ningún certificado la mueve. Lo que un certificado sí compra —una **identidad de editor estable**, para que una regla de AppLocker/WDAC o una excepción de Defender se escriban UNA vez y sobrevivan a los autoupdates por anillos, en vez de reautorizar hash por hash— **se consigue gratis dentro de una flota propia**, porque las máquinas se enrolan a mano y con administrador: `deploy/firmar-windows.sh` firma con certificado propio y `deploy/confiar-editor-windows.ps1` lo instala, **rechazando el certificado si es una CA o si su EKU no está acotado a firmar código** (en el almacén raíz, uno sin acotar vale también para TLS). **Sigue costando plata un solo caso: una máquina que no administramos** —vender a un cliente—, y ahí lo paga el contrato. **Lo que queda acá es una medición gratis**: `Apply()` ya reemplaza el binario en la MISMA ruta (`internal/selfupdate/updater.go`), así que la excepción por ruta debería sobrevivir a una autoactualización; falta correrlo en `kernelos-pc`. **Sin probar**: el viaje de ida y vuelta de `osslsigncode` (no está instalado; pide `sudo`). **2026-09-05 — SE INTENTÓ Y SE MIDIÓ EL COSTO EXACTO.** Se corrió `deploy/actualizar-agente-windows.sh davantis-1` con la máquina sana (uptime 5,9 h, CPU 10 %, latido de hace 30 s). Falló en el paso 3 y **falló bien**: `Invoke-WebRequest : Unable to connect to the remote server` contra `100.114.63.7:8899`, mientras esa misma máquina le late al cerebro sin problema. El guion verificó el sha en destino, no coincidió, borró el archivo y **cortó antes de tocar el agente** — `davantis-1` quedó intacta. Con eso, la lista blanca por archivo pasa de «medida el 2026-09-01» a **vigente hoy**, y la consecuencia se puede decir sin rodeos: **el agente de `davantis-1` NO se puede actualizar por el canal de comandos, y no es cuestión de elegir mejor el transporte** — `powershell.exe`, `curl.exe` y `bitsadmin.exe` son tres ejecutables distintos y ninguno está en la lista; el único que alcanza el tailnet es `musubi.exe` en su ruta exacta. Quedan salidas, y **al mirarlas de cerca son DOS y no tres**. (a) ~~la autoactualización, que corre ADENTRO de `musubi.exe` y por lo tanto sí está autorizada~~ **NO SIRVE, y no por lo que escribí una hora antes.** Dije «hoy no se puede probar porque tira de releases de GitHub y esta rama no tiene ninguno»; eso es la mitad menor del problema. La razón real es un **círculo**: `runUpdate` exige un manifiesto firmado y lo verifica con la clave pública EMPOTRADA AL COMPILAR, y `construir.sh` avisa en cada corrida que sin `MUSUBI_RELEASE_PUBKEY` «este binario NO va a poder auto-actualizarse (a propósito)» — que es como se compilaron todos los agentes de esta flota. `VerificarFirma` **falla cerrado** y lo dice con todas las letras: «este binario no trae una clave pública de release válida (0 bytes) … actualizar sin verificar es peor que no actualizar». O sea que para que `davantis-1` pueda autoactualizarse habría que instalarle antes un binario CON la clave, y instalarlo es exactamente lo que la lista blanca impide. Publicar un release no mueve nada mientras el binario de esa máquina no pueda verificarlo. (Y el agente tampoco se actualiza solo: `selfupdate` lo usa únicamente el comando manual `musubi update`.) Así que las salidas son: (b) alguien con teclado en esa máquina; (c) sumar otro ejecutable a la excepción de NordVPN. *Dato menor pero útil*: ahí la instalación es `C:\Users\Administrator\AppData\Local\Musubi` y no la del usuario, y el guion la derivó bien porque saca la carpeta del proceso en uso (A71) en vez de `%LOCALAPPDATA%`. | **acción del operador** (③ · firma de código; el costo y el alcance están en la columna de al lado) |
| A32 | **Las alertas no se ven en el CRM** | `public.alertas` se llena y la vista `alertas_activas` existe, pero **ninguna página las muestra**: hoy sólo se ven por Telegram o por SQL. Falta una vista en `crm-musubi.git` (Next.js, ya usa `@supabase/ssr`). **Gio decidió posponerlo el 2026-08-27**: las alertas llegan al teléfono y quedan escritas, que es lo que importa; lo visual espera a que se ordene el monitoreo (era **A33**, hoy **B20**). **Ojo con esa espera**: la decisión se tomó el 2026-08-29 y su consecuencia (d) dice que **desbloquea A32**, así que lo que sigue pendiente acá es la PÁGINA, no la decisión. | **sin asignar** (decisión de gio) |
| A14 | **Grabación de sesión de pantalla** | Decisión legal antes que técnica; no se hace sin que alguien la tome. | sin asignar |
| A18 | **Pantalla en Android** (scrcpy sobre ADB) | La matriz de S1 concede `screen` a Tier C, pero el motor es otro distinto del de RustDesk. **Su sombra ya está tapada (S6c)**: pedir la pantalla de un Tier C se NIEGA y la capacidad inerte se ve en el inventario y en el panel. Falta el motor. | **S8b** |
| A20 | **iOS: medir o controlar** | Requiere un MDM con perfil de supervisión — un producto entero. Musubi lo tiene en el inventario y lo dice. **Puede que nunca se haga, y está bien.** | sin asignar |
| A17 | **SNMP / MQTT / Redfish** | Los tres piden una librería (dependencia nueva) o un protocolo binario a mano. SSH cubre routers, NAS, Raspberry Pis y servers sin agente — la mayoría de lo que hay. | **S7c** |
| A26 | **`musubi shell` no funciona desde Windows** | El modo crudo se pide con `stty`, que no existe en la consola de Windows (ahí es `SetConsoleMode`). Desde Linux o macOS sí, contra cualquier Tier B. | **S5d** |
| A27 | **La ventana no se redimensiona (SIGWINCH)** | No es «no se hizo»: el transporte elegido no lo permite. En Tier B el pty lo posee el `sshd` remoto y en Tier A lo posee `script`, así que **no tenemos su descriptor maestro** y no hay a quién mandarle un `TIOCSWINSZ`. El tamaño se fija al abrir. **Medido contra un `sshd` real (S7b)**: el `ioctl` del pty remoto da `0 0`, pero `tput` devuelve 24/80 y `top` dibuja — el fallback por `LINES`/`COLUMNS` alcanza para lo que se usa. Si el redimensionado importa de verdad, obliga a escribir el pty a mano —ioctls por OS y por arquitectura— y entonces se paga entero. | **S5d** |
| A37 | **La identidad del relay sólo está a salvo de la mitad de las cosas** | `~/musubi-rustdesk/data/id_ed25519` es la identidad del relay: si se pierde, el relay vuelve con OTRA clave y **todos los clientes de la flota dejan de conectar hasta que alguien los reconfigure uno por uno**. **Media parte resuelta (2026-08-27)**: `preparar.sh` deja una copia en `.musubi/backups/rustdesk-relay/` con permiso 0600 —más cerrado que el 0644 del original— y un `LEEME.txt` con el procedimiento de restauración. Eso cubre que el volumen se borre, un `preparar.sh` mal corrido, o que el contenedor se lleve el archivo. **Lo que sigue abierto es lo otro**: la copia vive en el MISMO disco, y el backup del cerebro **sigue siendo local-only** por decisión de gio del 2026-08-27. Contra perder el host no protege nada, y eso está dicho en la salida del script y custodiado por una prueba — un respaldo que no aclara contra qué NO protege es peor que ninguno, porque alguien deja de buscar el de verdad. | **acción del operador** (③ · `BACKUP_REMOTE`) |
| A41 | **El empuje no tiene backoff con memoria entre ticks** | Un destino caído se reintenta cada 30 s para siempre, con el mismo intervalo. No hay outbox ni espaciado creciente: el reintento ES el próximo tick. Está acotado a propósito —el aviso de un fallo permanente sale UNA vez y `musubi_push_failures_total` cuenta el resto—, así que el costo real de un destino muerto es un POST fallido cada 30 s contra loopback. **Se revisa si el destino alguna vez deja de ser loopback**: contra un collector remoto, reintentar sin espaciar es exactamente cómo se martilla a alguien que ya está caído. | **sin asignar** (después de que el push tenga un destino remoto) |
| A77 | **Dos máquinas del tailnet no están en la flota, y la `raspberrypi` sí sostiene algo** | El tailnet tiene cinco nodos y la flota cuatro devices: **`davantis` (esta máquina, la de desarrollo) y `raspberrypi` no están enroladas**. No es una omisión inocua: el 2026-09-02 se descubrió que el `musubi` local de `davantis` era **`0.107.0` del 27 de agosto —veintitrés versiones atrás—** y que su daemon MCP no arrancaba (`el esquema de la base es más nuevo que este binario`). El fail-closed de las migraciones hizo su trabajo y dijo qué hacer, pero **nadie lo dijo antes**: es A68 otra vez, y `musubi_fleet_device_agent_stale` **no lo cubre** justamente porque esa máquina no está en la flota. La decisión sobre `davantis` no es obvia y por eso sigue siendo cabo y no tarea: enrolar la máquina de desarrollo la mete en el mismo tablero que la producción, con su ruido; no enrolarla deja fuera del radar al equipo desde el que se opera todo. **LA PREGUNTA DE LA `raspberrypi` YA NO ESTÁ ABIERTA — medida el 2026-09-04 y la respuesta es SÍ.** (1) Ni el repo ni la configuración de `musubi-server` (`monitoring/`, `musubi-prometheus/`, `/etc/musubi`) la nombran una sola vez: **nada de Musubi depende de ella**, así que si muere no se cae nada nuestro. (2) Pero ella sí sirve algo: está en línea, con conexión **directa** desde una IP pública DISTINTA de la de `musubi-server` —las dos WAN quedan FUERA de este repo, que es PÚBLICO; viven en Vaultwarden, estuvieron escritas acá del 2026-09-04 al 2026-11-17 y hay que tratarlas como QUEMADAS—, o sea que **está en otro sitio, no en la misma LAN**. Tiene el 22 abierto (sin acceso desde acá: `Permission denied (publickey,password)`) y el **8080 sirviendo un `BaseHTTP/0.6` de Python 3.9.2** que a un `GET /` sin credenciales contesta **`200 OK` con `response_code: ERROR_NO_CMD`**: es un endpoint que **espera comandos** y procesó el pedido sin pedir nada. No se probó ningún comando —la pregunta era si sostiene algo, no qué se le puede hacer—, y con eso alcanza. **Lo que queda para gio es una decisión, ya no una averiguación**: hay un receptor de comandos vivo en otro sitio, fuera del inventario, sin alertas y sin nadie que sepa qué corre ahí. | **gio** (qué hacer con la `raspberrypi`; enrolar `davantis` sigue sin asignar) |
| A79 | **Una máquina que se reinicia sola no producía ninguna alerta, y el uptime se exportaba desde el principio** | `musubi_fleet_device_uptime_seconds` estaba en las 21 series de flota desde que existe el exportador y **ninguna de las 22 reglas lo miraba**. Encontrado el 2026-09-03 leyendo el registro de eventos de `davantis-1` mientras se perseguía un cuelgue: **trece apagones sucios en diez días** —evento 41, doce con `BugcheckCode=0`, o sea sin pantalla azul: a la máquina la cortaron—. La flota los vio todos y no dijo nada. **Y lo peor no es que faltara la alerta**: `MaquinaCaida` SÍ disparó cada vez y se resolvió sola a los pocos minutos, cuando la máquina volvía. Trece avisos que aparecen y se apagan solos se leen como ruido de red, no como «esta PC se está cayendo» — el patrón sólo existe si alguien lo cuenta, y contar es justo lo que un humano no hace. **Se cerró el mismo día** con `MaquinaSeReinicio` (`uptime < 1800` con la guarda de máquina caída, y su sección de runbook), que sube las reglas de flota a 23. **La primera versión de esa regla contaba (`resets(...[24h]) >= 2`) y no servía**: medida contra los datos reales antes de desplegarla, `resets` tocó un máximo de 1 en diez días —0 de 69 horas llegaron a 2— porque los cortes de esa máquina caen a 44 horas uno de otro, y agrandar la ventana tampoco iba porque el TSDB de este Prometheus arranca el 2026-08-31 17:44 (perdió su historia ese día, con retención declarada de 90 d). La versión que quedó se probó al revés: habría disparado en los DOS reinicios guardados y en ninguna otra muestra de tres días. **Lo que queda abierto es la causa, y no es de software**: `BugcheckCode=0` y cero errores de WHEA dejan afuera al sistema operativo —fuente, corriente de pared, térmica o un cuelgue duro—, y la térmica es la única que la flota podría ver sola. ~~**No puede**: `musubi_fleet_device_temperature_celsius` la reporta UNA sola máquina de tres, y `davantis-1` no es esa.~~ **2026-09-05 — MEDIO DESTRABADO, y lo que queda trabado es justo la máquina de esta fila.** Se implementó la temperatura en Windows (A2) y se corrió en hardware real: `gio` reporta **27,85 °C**, verificado contra una consulta directa a WMI en esa misma máquina (`CurrentTemperature=3010` decikelvin = 27,85 °C exactos). La serie pasó de **1 de 4 máquinas a 2 de 4**. Pero `davantis-1` **sigue afuera y no por falta de código**: su agente no se puede actualizar por el canal —ver A31, medido el mismo día—, así que la única causa de A79 que la flota podría ver sola sigue sin poder verse EN LA MÁQUINA QUE TIENE LOS QUINCE APAGONES. Los dos cabos se tocan acá: A79 espera una medición que A31 impide entregar. **2026-09-05, MÁS TARDE — ESTO QUEDÓ VIEJO Y LO CORRIGE A90: `davantis-1` SÍ reporta temperatura** desde las 01:14 de ese día, así que la serie está en 3 de 4 máquinas y el problema ya no es de canal. **Es peor: la serie llega y no puede ver nada.** Las dos Windows reportan `27.850000000000023` con `stddev_over_time` **exactamente 0** sobre toda su historia, mientras `davantis-1` iba de 5,9 % a 86,3 % de CPU en la misma ventana. Son 3010 decikelvin —una constante que el firmware publica y no mide—, el mismo número en dos equipos de hardware distinto. Así que la única causa de A79 que la flota podría ver sola sigue sin poder verse en la máquina de los quince apagones, y ahora se sabe que **no es por falta de código ni de canal**: el arreglo de la elección de zona no porta, porque ahí hay una sola zona ACPI y no hay nada mejor que elegir. Ver A90. | **gio** (el hardware) |
| A96 | **Hay DOS `config.yaml` y manda el del repo: leer el del home dice lo contrario de la verdad, con cara de evidencia dura** | El `musubi daemon` corre con `cwd` en el proyecto, así que la configuración que gobierna es `<repo>/.musubi/config.yaml` y **no** `~/.musubi/config.yaml`. Hoy difieren en lo que más importa para diagnosticar: en el del repo `sync.enabled` es **true**, con `central_url` y `auth_token_env: MUSUBI_TOKEN` y drain cada 30 s; en el del home es **false**. **Medido el 2026-09-05**, persiguiendo la tormenta de 401 de A88/A89: se leyó el config del home, se vio «el sync está apagado» y se concluyó «entonces los daemons no pueden ser los que golpean» — descartando la causa correcta, que eran exactamente los daemons. El costo fueron tres hipótesis falsas seguidas y un `kill` a dos procesos que no tenían la culpa. **Lo que hace peligroso a este defecto es que no se siente como una duda**: el archivo existe, se abre, el campo está ahí y dice algo terminante. Una lectura equivocada no falla, cierra la investigación. Es la misma familia que las dos `memory.db` —una vieja y una viva— que ya mordió antes, y que ninguna de las dos veces quedó registrada como cabo propio. Las salidas: (a) que `musubi doctor` diga CUÁL config está gobernando y señale las diferencias con el otro cuando existan los dos; (b) que el daemon loguee la ruta del config que cargó en su primera línea —hoy no la dice, y es un dato de una línea que habría ahorrado horas—; o (c) unificar, que es lo más limpio y lo más caro. La (b) es casi gratis y sirve aunque se hagan las otras. **2026-09-05 — LA (b) ESTÁ HECHA, y en su primer arranque en producción encontró el mismo defecto allá.** El cerebro ahora dice al arrancar la ruta ABSOLUTA del config que cargó y delata al que no gobierna; la primera línea del despliegue `0acf11a` fue: «configuración cargada de `/home/musubi/musubi-brain/.musubi/config.yaml`» y «OJO — también existe `/home/musubi/.musubi/config.yaml` y NO gobierna a este proceso». O sea que **el servidor tiene el mismo par de configs que la máquina de desarrollo**, y cualquiera que hubiera diagnosticado algo del cerebro abriendo el del home habría leído el que no manda — exactamente el error que abrió esta fila. No hizo falta buscarlo: el aviso lo cantó solo el primer día. **2026-09-05 — LA (a) YA ESTABA HECHA Y ESTA FILA NO LO DECÍA, y al ir a hacerla apareció otro cabo dentro de ella.** `musubi doctor --check config_que_gobierna` existe, nombra el que gobierna, detecta el otro y **lista las diferencias del bloque `sync`** (sin nombrar el token: `auth_token_env` es el NOMBRE de una variable, nunca su valor), y vive en `internal/memory` para que la CLI y la tool MCP contesten lo mismo. Corriéndolo acá contesta el par real de esta máquina. **PERO CERRABA CON «el que manda es el del directorio de trabajo», que es exactamente la afirmación que A109 midió como FALSA** —los daemons corren sin `MUSUBI_HOME` y con `CLAUDE_PROJECT_DIR`, así que la raíz sale de la variable y el cwd sólo coincide— **y que A109 corrigió en `cmd/musubi/main.go` y no acá**. La guarda que A109 escribió prueba el COMPORTAMIENTO de `workspaceDirConOrigen`, no que la afirmación no esté escrita en otro lado; por eso el hermano sobrevivió, en el check que existe justamente para contestar esta pregunta. Corregido: ahora dice lo que sabe —cuál gobierna— y apunta a la primera línea del arranque para la causa, porque el check recibe la raíz ya resuelta y no cómo se resolvió. **La guarda nueva `TestNadieLeDiceAlOperadorQueDecideElDirectorioDeTrabajo` recorre TODOS los `.go` de producción**, mira los LITERALES y no los comentarios (el defecto es lo que se le dice al operador; un comentario que explica la prohibición no manda a nadie a mirar el cwd) y junta todos los literales del archivo antes de buscar, porque un mensaje largo se escribe concatenado y partido en dos ninguno contendría la relación. **Y el sabotaje encontró un defecto en la propia guarda**: la primera versión buscaba la cadena exacta `manda el del directorio de trabajo` y el defecto real decía «manda ES EL del directorio de trabajo» — dos palabras de más, y la guarda **habría pasado en verde sobre la instancia que la hizo existir**. Ahora busca la relación y no la frase; sabotaje en rojo y su otra dirección en verde. **Sigue abierta sólo la (c)** —unificar—, que es la más limpia y la más cara, y arrastra que `internal/memory/database.go` usa la PRESENCIA del archivo como señal de política de outbox, así que hay que mover ese gate en el mismo commit. | **gio** (falta sólo la (c): decidir si la quiere) |
| A90 | **La temperatura de las dos Windows es una constante del firmware: la serie existe, llega puntual, y no puede ver nada** | El arreglo de la zona térmica en Linux (`b97a81c`) destapó que las otras dos máquinas tienen el mismo síntoma y peor causa. **Medido el 2026-09-05 sobre toda la historia disponible de cada serie**: `min_over_time == max_over_time` para las dos, `27.850000000000023` en los dos extremos, y `stddev_over_time` **exactamente 0** a 2 h y a 7 d — contra 2,9 de `musubi-server`, que después del arreglo se mueve entre 31 y 46. **La excusa de la ociosidad queda descartada por medición**: en la misma ventana con cobertura térmica, `davantis-1` fue de **5,9 % a 86,3 % de CPU** —pico a las 01:53:56, con muestras térmicas a 01:52:48 y 01:56:48, las dos idénticas hasta el último dígito— y la temperatura no movió nada. 27,85 °C son **3010 decikelvin exactos**, el MISMO número en dos equipos de hardware distinto (`gio` 24 núcleos, `davantis-1` 8). **No es el defecto que se arregló en Linux y por eso no hay arreglo barato**: allá había varias zonas y el código elegía la peor (`acpitz` sobre `x86_pkg_temp`), y se resolvió eligiendo; acá el registro anota **una sola zona ACPI** (`ACPI\ThermalZone\TZ00_0`, `CurrentTemperature=3010`), así que no hay nada mejor que elegir — es un valor que el firmware publica y no mide. La aritmética está bien: `3010.0/10 - 273.15` da exactamente `27.850000000000023` y `internal/fleet/tempwindows.go` lo calcula así, sin constante empotrada. **La consecuencia es que A79 sigue trabado en la máquina de los quince apagones**: `TemperaturaAlta` (`> 85` con sus guardas, `for: 10m`) está en `inactive` y no puede disparar en ninguna de las dos. Y dos textos quedaron viejos: la anotación de la alerta dice que en Windows la serie está **ausente** —no lo está, evalúa siempre falsa, que es peor— y A79 dice que `davantis-1` «sigue afuera» cuando **reporta térmica desde las 01:14 de ese día**. Lo que falta decidir es si vale la pena otra fuente (LibreHardwareMonitor, IPMI, un sensor físico) para una máquina sola, o si la causa de A79 se persigue por afuera de la flota. | **gio** (el hardware, y si se paga otra fuente) |
| A92 | **`davantis-1` tiene DOS agentes latiendo sobre la misma fila, y eso deja a `AgenteDesactualizado` estructuralmente incapaz de disparar justo ahí** | Seis lecturas seguidas de la misma fila (sqlite en modo `ro`, cada 8 s) alternan versión: `0.131.0-flota.49b26b2` y `0.130.0-flota.e140e0c`, con **caps, `puede_preguntar`, `os` y `arch` idénticos** — es la misma fila con dos escritores. `last_sample.tomada` muestra **dos cadencias de ~32 s entrelazadas**, y hay dos muestras a **3 s** una de otra (05:59:19 con una versión, 05:59:22 con la otra). Qué tan viejo es el binario de más: `git rev-list --count e140e0c..b97a81c` = **150 commits**, del 2026-09-02, y `git merge-base --is-ancestor e140e0c a243281` da SÍ — es anterior incluso al cerebro que se acaba de reemplazar. **El efecto sobre la alerta es el que importa**: `changes(musubi_fleet_device_agent_stale[20m])` da **8** para `davantis-1` (contra 1 en `gio` y 0 en `musubi-server`), y de 40 muestras en veinte minutos **17 dicen «desactualizada»** — el 42 %. Pero la serie vuelve a 0 cada ~minuto, así que **nunca acumula las 6 h continuas que pide `for: 21600`**: la única alerta diseñada para avisar «esta máquina quedó atrás» no puede disparar en la máquina que tiene un binario de 150 commits atrás. `/api/v1/alerts` tiene un `pending AgenteDesactualizado` y es de `gio`; `davantis-1` no aparece. **Y hay un segundo daño más callado**: `agent_version` y `last_sample` los escriben procesos distintos, así que la fila es un mezclado y el par no es coherente — cualquier lectura que los cruce (por ejemplo «por qué versión falta este campo») miente. Es el mismo modo de falla silencioso de siempre, en el eje de versiones: nada rojo, todo verde, el eje apagado. Y es la máquina de A79. **La salida no es obvia y no es de software**: hay que entrar a esa Windows, ver qué dos servicios/tareas están corriendo `musubi` y matar el viejo — probablemente un residuo del intento de actualización de A31, donde el binario se reemplazó por un camino y el lanzador quedó apuntando al otro. Requiere permiso explícito sobre esa máquina. **2026-09-05 — CERRADO. gio autorizó enumerar y matar, y el zombi murió a las 14:5x.** La causa quedó MEDIDA y no inferida, que es lo que cambió respecto de la primera lectura. Los tres agentes decían lanzarse desde el MISMO `...\Local\Musubi\musubi.exe`, y la frontera es la fecha de escritura de ese archivo: **01:13:15 del 05/09**. PID 7180 arrancó el **04/09 a las 17:43:22 —ANTES—** así que corría una imagen que ya no existe en disco; los otros dos (01:14:38 y 09:13:06) arrancaron después. Lo que lo cierra es que **`musubi.exe` reporta `49b26b2`** y el proceso que escribía `e140e0c` arrancó antes de que ese archivo existiera con ese contenido: es el mecanismo que `cambiar-agente.cmd` documenta —el paso [2] renombra el binario en uso y el proceso viejo sigue vivo con la imagen renombrada—, confirmado por medición. **CORRECCIÓN DE UNA MEDICIÓN MÍA, del mismo día.** Escribí acá que «NINGUNO de los tres binarios reporta `e140e0c`» y que la versión vieja «estaba sólo en la memoria del proceso». **Las dos afirmaciones eran falsas.** `musubi.exe.viejo` **ES** `0.130.0-flota.e140e0c` — lo destapó la otra sesión al no poder medirlo y decirlo. Mi bucle de PowerShell hacía `$v = & $p version` con `$ErrorActionPreference='SilentlyContinue'`, y para un archivo cuya extensión no está en `PATHEXT` el `&` lanza «Cannot run a document in the middle of a pipeline»: **la asignación no se ejecuta y `$v` conserva el valor de la iteración ANTERIOR**. Así que reporté la versión de `musubi.exe` como si fuera la del `.viejo`. Una medición con la forma correcta, en el lugar correcto, contestando la pregunta previa — la misma familia que todo lo demás de hoy. Verificado por tres caminos: `&` (excepción), `Start-Process` con `-NoNewWindow` (que va por CreateProcess y **no** mira la extensión) y copiar el archivo a `.exe` (control): los dos últimos dan `e140e0c`, con el sha del original. **La conclusión de A92 no cambia** —el zombi era el 7180 y matarlo estabilizó la fila— pero el relato sí: la versión vieja SÍ está en disco, como `musubi.exe.viejo`, y eso es más simple y más creíble que «existía sólo en memoria». Lección de método: `-ErrorActionPreference` en `SilentlyContinue` dentro de un bucle convierte un fallo en un dato viejo. **Después de matar el 7180, la fila reporta `49b26b2` estable en tres muestras**: dejó de alternar, y con eso `AgenteDesactualizado` recupera la capacidad de disparar. **DOS COSAS QUE VALE DEJAR ESCRITAS.** (1) La máquina se cayó sola en medio de la medición —apagón 16 de A79, visto en vivo con `tailscale status` como fuente independiente del agente— y **NO reinició**: al volver, los tres PIDs eran los mismos, así que perdió red y no energía. Eso refutó una hipótesis de la otra sesión y una inferencia mía, las dos razonables y las dos falsas. (2) El comando de kill quedó `entregado` y NUNCA reportó resultado, porque **el agente que lo tomó era el 7180 y se mató a sí mismo antes de poder contestar**. La guarda que le puse —abortar si la ruta o la hora de arranque no coinciden— nunca hizo falta, pero era la decisión correcta por un motivo que no había previsto: el primer intento se encoló 65 s DESPUÉS de que la máquina ya estuviera muerta, y habría corrido contra PIDs de otra vida. **QUEDA UNA COSA SIN HACER, y es otra decisión**: siguen DOS agentes latiendo sobre la misma fila (17016 y 5040), los dos con el binario nuevo. Ya no hay versión que alterne, pero son dos escritores para una fila. Consolidar a uno no está cubierto por «matar el viejo». **2026-09-10 — ESTA FILA TENÍA UNA CELDA DE ESTADO INVISIBLE, y decía lo contrario de la que se ve.** Adentro del cuerpo había un `\| **gio** ✔ cerrado; queda consolidar a un solo agente \|` con las barras ESCAPADAS: no se renderiza como celda, así que el registro mostraba `— (cerrado)` mientras el texto de al lado admitía un pendiente. Es el defecto de B20 y A112 otra vez —una celda que existe en el archivo y no existe para quien lo lee—, y acá tapó un cabo abierto en vez de una palabra. La fila SE QUEDA en la tabla 1: lo que su título denuncia está arreglado, pero lo que su propio cuerpo declara sin hacer —«siguen DOS agentes latiendo sobre la misma fila»— no lo está, y no es código: es una decisión sobre una máquina de gio. | **gio** — falta consolidar a un solo agente en `davantis-1` |
| A94 | **Tres de las cuatro máquinas dicen que no saben preguntar, `gio` incluida: hoy `avisa` no le avisa a nadie y `pide` sería un candado total** | El eje de consentimiento tiene cuatro grados (`libre` < `avisa` < `pide` < `prohibido`) y los dos del medio dependen de que la máquina pueda hablarle a quien está sentado adelante. **Medido el 2026-09-05**: `puede_preguntar` es false en tres de las cuatro máquinas de la flota, y una de ellas es `gio` — la máquina de escritorio donde alguien está efectivamente sentado. Consecuencia: en esas tres, **`avisa` es indistinguible de `libre`** (nadie recibe el aviso) y **`pide` es indistinguible de `prohibido`** (no hay a quién preguntar, así que la respuesta nunca llega). El eje tiene cuatro grados y en tres de cuatro máquinas ofrece dos. Esto NO es una falla del eje —el diseño ya contempla degradar cuando no se puede preguntar, y `ConsentimientoEfectivo` lo hace— pero convierte en decorativa la mitad de la matriz justo en las máquinas donde importaría, y hace que A86 (endurecer `exec` bajo `pide`) tenga en la práctica el efecto de `prohibido` y no el de «pedile permiso». **Se junta con A91**: ahí `pide` no frena al auto-heal, acá `pide` tampoco puede preguntarle a nadie, así que el grado no significa lo que su nombre dice por dos motivos distintos y hay que arreglar los dos para que signifique algo. Lo que falta es decidir si el avisador se despliega en `gio` —hay código (`cmd/musubi/avisador.go`) y A57 lo cerró— o si se acepta que en esta flota el eje tiene dos grados y se documenta así en vez de ofrecer cuatro. **2026-09-05, MÁS TARDE — CORRIJO ESTA FILA: LA ESCRIBÍ YO Y EXAGERABA, y la corrección la hace MÁS puntiaguda, no menos.** «Tres de las cuatro» es numéricamente cierto y engañoso, porque dos de esos tres NO son un hueco: `altura-db` es **Tier B**, no corre nuestro binario y no tiene con qué preguntar por construcción; `musubi-server` es un servidor sin escritorio, donde `avisa` y `pide` no significan nada porque no hay nadie sentado. Contarlos infla el problema y esconde el real. **Sólo DOS máquinas podrían preguntar alguna vez —las dos Windows de escritorio— y una puede y la otra no**: `davantis-1` reporta `puede_preguntar = true` y `gio` `false`. Mismo SO, mismo tier, mismo rol. **Y `puede_preguntar` NO es configuración: es una capacidad MEDIDA** (`cmd/musubi/avisador_windows.go`), que comprueba la sesión del proceso con `ProcessIdToSessionId` — un servicio de Windows corre en la SESIÓN 0, aislada del escritorio, donde un `MessageBox` no falla y no lo ve nadie. **Así que «desplegar el avisador» NO arregla nada: el avisador YA ESTÁ en el binario y es justamente lo que reporta `false`.** Lo que hay que cambiar es CÓMO se lanza el agente en `gio` —de servicio a Tarea Programada `-AtLogOn`, en la sesión del usuario— que es exactamente lo que `davantis-1` hace y lo que el propio mensaje de error del código recomienda con esas palabras. Medido en `davantis-1`: `\Musubi Agente de Flota :: wscript.exe //B agente-oculto.vbs`, tarea programada, no servicio. Es la forma dominante de defecto de este track otra vez, esta vez en el DESPLIEGUE y no en el código: la cautela aplicada en una máquina y ausente en su hermana. | **gio** (autorizar cambiar el lanzador del agente en SU máquina) |
| A95 | **La guarda del sobre de llamada la tiene el central y no el binario local, así que el defecto sólo aparece como dead-letter que nadie lee** | La guarda de `internal/memory/sobre_de_llamada.go` —que impide guardar una observación con el cierre de su propia llamada pegado adentro del `content`, perdiendo `mem_type` e `importance` en silencio— vive en `saveObservation` del cerebro. **Un binario local más viejo no la tiene**, así que guarda la fila mal formada sin protestar, y recién falla cuando el sync intenta empujarla al central, que sí la rechaza. **Medido por otra sesión el 2026-09-05: 8 filas así.** El problema no es el rechazo —es correcto— sino **dónde aparece**: en el `dead-letter` del outbox, con el motivo en `last_error`, una superficie que nadie mira y que no tiene alerta. Es la misma forma que A88/A89: el sistema sabe qué pasó, lo anota, y la anotación no llega a ningún ojo. Y es la forma inversa de la familia que este track persigue: acá no es que N caminos deberían hacer lo mismo y N-1 lo hacen — es que **el camino estricto y el permisivo están en máquinas distintas**, así que la validación depende de qué binario te tocó. Las salidas son dos y no son excluyentes: (a) que el chequeo del doctor `swallowed_envelope` corra también localmente y no sólo contra el central, y (b) que el dead-letter del outbox tenga alerta —hoy creció de 7 a 10 en una hora con `sent` congelado en 2034 y nadie se enteró—. Medido y reportado por `musubi-ce`; queda acá porque cruza los dos lados. | (sin asignar — (b) es la que hace visible a todas las demás) |
| A116 | **El latido lleva un TECHO de 64 servicios y el recorte NO viaja, así que el cerebro lee una lista truncada como si fuera el inventario completo — y revoca lo que no vino** | Encontrado el 2026-09-05 limpiando 24 contenedores parados que gio pidió sacar de `davantis-1`. Al verificar quedó a la vista lo otro: **los 11 contenedores de `altura-erp` que están CORRIENDO no se reportan, y nunca se reportaron.** El mecanismo es `serviciosParaElLatido` (cmd/musubi/servicios.go): ordena por `prioridadDeReporte` —fallado 0, detenido 1, corriendo 2, desconocido 3—, **a igualdad desempata por NOMBRE**, y corta en `fleet.ServiciosPorLatido = 64`. `davantis-1` reporta exactamente 64: está EN el tope, o sea truncando. Los 24 supabase parados se comían el presupuesto **por estar parados** —prioridad más alta— y desplazaban a los que funcionan; borrados ésos, los de `altura-erp` siguen afuera porque `supabase_*` empieza con `s` y pierde el desempate alfabético contra el catálogo de servicios de Windows. **O sea que lo primero que se deja de ver es lo que anda bien, y en una máquina con muchos servicios eso incluye el stack de producción entero.** **LA PARTE QUE LO VUELVE INVISIBLE:** `fleet.ReporteServicio` lleva sólo `Nombre`, `Clase` y `Salud` — **no lleva «me quedaron N afuera»**. Del lado del cerebro, una lista truncada de 64 es INDISTINGUIBLE de un inventario completo de 64. El agente sí lo dice, con `avisarUnaVez`, en su propio log, en la máquina, una vez por arranque del proceso: donde nadie mira. **Y LA PODA LA TOMA COMO AUTORIDAD**, que es lo que convierte una ceguera en una afirmación falsa: `PodarServiciosAusentes` hace `UPDATE services SET revoked = 1 WHERE device_id = ? AND revoked = 0 AND declared = 0 AND name NOT IN (vivos)` — **global por máquina, no por clase**. Así que el cerebro no sólo no ve `altura-erp`: **anotó que ya no está**. Medido: 26 servicios de clase `docker` y 87 de Windows marcados `revoked = 1` en esa máquina por la misma rotación. Y hay una trampa al diagnosticar esto: `musubi_fleet_services` **esconde los revocados por default**, así que sin `incluir_revocados: true` parece que se borraron y no que se marcaron. **QUIÉN DECIDE CON ESA LISTA:** `ServicioCaido`, `ServicioSinNoticias` y `MaquinaSinInventario` la leen como si fuera el inventario de la máquina. La guarda que existe —`TestPodarServiciosAusentesConListaVaciaNoBorraNada`, el early-return de `len(vivos) == 0 && !vacioAfirma`— cubre la lista TOTALMENTE vacía y no un hueco con forma de clase o de prioridad: es la lección aprendida de un lado y no del hermano, otra vez. **EL ARREGLO NO ES EL NÚMERO 64.** Un techo es defendible —un latido no puede crecer sin límite— y discutirlo es una decisión de producto. Lo que no es defendible es el silencio: un conteo que no sale de la máquina convierte «vi 64 de 76» en «hay 64», y a partir de ahí todo lo que se apoye en esa lista decide con un dato falso que se ve sano. Lo que hace falta es que el recorte VIAJE: un campo en el reporte, una serie, y una alerta — con eso el problema deja de ser invisible en toda la flota y no sólo en la máquina donde se lo encontró de casualidad. Una alternativa complementaria, más barata y de menor alcance, es filtrar qué servicios de Windows vale la pena enumerar: 64 servicios de Windows en un escritorio son casi todos ruido del sistema operativo. **Cómo se encontró importa**: no lo mostró ninguna guarda ni ninguna alerta. Lo mostró contar —`len(services) == 64` contra un tope que es exactamente 64— después de que una limpieza pedida por otra razón cambiara los números. Igual que A115: la conducta era lo único que lo decía. **2026-09-05 — CERRADO EN EL REPO. gio pidió LAS DOS, y son dos cosas distintas que conviene no mezclar.** **(1) EL RECORTE VIAJA, Y UNA LISTA RECORTADA YA NO AUTORIZA A PODAR** — que es la mitad de correctitud. El agente manda `servicios_omitidos` con el inventario (y el número entra en la HUELLA: si no, una máquina que deja de truncar sin que cambien los 64 visibles se quedaría con el valor viejo del otro lado). El cerebro lo guarda en `devices.servicios_omitidos` (esquema **48**) y **suspende la poda mientras haya recorte**: no se puede podar «sólo los que vinieron» porque el cerebro sabe CUÁNTOS faltan, no CUÁLES, así que la única respuesta correcta es no podar — lo que llegó se guarda igual, y se apaga la única operación que afirma algo sobre lo que NO llegó. Se escribe SIEMPRE, incluido el 0: un número que sólo se escribe cuando hay problema no puede decir que el problema se fue, y la poda quedaría suspendida para siempre sobre una condición que ya no existe. Sale por `musubi_fleet_device_services_omitted` —**siempre presente, incluido el 0**, al revés que `token_rotable`, y el porqué está escrito al lado: allá el 0 sería una acusación que nadie midió, acá es lo que hace hoy un agente viejo— y la mira `InventarioDeServiciosIncompleto`, con su sección de RUNBOOK. **Es la regla que YA ESTABA ESCRITA en `cmd/musubi/servicios.go` para una fuente rota** —«el inventario se manda COMPLETO o NO SE MANDA»— aplicada al hermano que se había quedado afuera; acá no se puede no mandar, porque el techo es permanente y esa máquina no reportaría nunca, así que la lista viaja anotada y lo que se apaga es la poda. **(2) EL ALCANCE DE WINDOWS, que es distinto del techo y la distinción importa.** El techo corta por prioridad y desempata ALFABÉTICAMENTE: qué se pierde depende de cómo se llame y cambia solo — arbitrario y silencioso, y por eso se cuenta. Lo nuevo es una regla de alcance, estable y escrita en el RUNBOOK: **la plomería del sistema operativo que está corriendo bien no se enumera**, reconocida por dónde EJECUTA (`PathName` bajo `<unidad>:\\Windows\\`) y **no por una lista de nombres**, que se pudre con cada versión y esconde lo que no previó (A93). Dos cosas que esa regla NO hace, las dos deliberadas y las dos con su aserción: la plomería **rota** sí viaja —un `Dhcp` detenido es justo lo que hay que ver— y un servicio **sin `PathName` se reporta igual**, porque esconder algo por un campo que faltó es indistinguible de que no exista. Medido sobre los 65 que reportaba `davantis-1`: la mayoría era `RpcSs`, `DcomLaunch`, `EventLog`, `Winmgmt`, `gpsvc`, y contra el tope quedaban apretados `Tailscale`, el antivirus y los contenedores. **Cuatro sabotajes, cuatro rojos con mensajes distintos**, y uno de los hallazgos fue de la prueba contra sí misma: el CSV de prueba estaba mal escapado, el parser devolvió `nil`, y **dos aserciones de la forma «X no está» pasaron por AUSENCIA y no por acierto** — ahora hay un control que corta si el parseo no produjo nada. **Lo que falta es despliegue y no trabajo**: el esquema 48 necesita redesplegar el cerebro, y el alcance de Windows necesita actualizar el agente de `davantis-1`. **2026-09-10 — «ESQUEMA 48» ESTÁ OBSOLETO POR CINCO MIGRACIONES Y ADEMÁS SEÑALA OTRA COSA.** Verificado en `f9be15a`: la **48** de hoy es `schema_read_floor`, y `devices.servicios_omitidos` —la columna de esta fila— vive en la **51** (`cuantos_servicios_no_entraron`). Las 49…53 entraron después de la última edición de este registro y nada las custodiaba desde acá: el registro mandaba desplegar un número que el repo ya había pasado y que además nombra otra migración. EL OBJETIVO NO SE ESCRIBE COMO NÚMERO: es el esquema VIGENTE del repo, que sale de `internal/memory/migrations.go`. Un número acá es un derivado escrito a mano, o sea una copia — y se queda viejo con la próxima migración, que es exactamente lo que esta fila denuncia. **2026-09-16 — EL BLOQUEO QUE ESTA FILA DECLARA ESTÁ SATISFECHO, Y SE MIDIÓ EN EL SERVIDOR, NO SE SUPUSO.** `deploy/verificar-despliegue.sh` corrido hoy contra `musubi-server` —vía `musubi-comparar.service`, que es el instrumento que el repo tiene para esto y ya corre por timer— contesta **«✔ la base está en el esquema 57, que es al que apunta el binario»**. Ese chequeo no lee nada local: saca el número del binario del cerebro con `musubi version --esquema` y el de la base leyendo los bytes 60-63 de `/home/musubi/musubi-brain/.musubi/memory.db`, los dos EN EL SERVIDOR. Y 57 es también la última migración del repo (`expansion_como_relevancia_elegida`). La columna `devices.servicios_omitidos` entra en la migración **51**, así que a esquema 57 YA EXISTE. **LO QUE NO SE VERIFICÓ, Y POR ESO NO SE CIERRA LA FILA**: que el dato VIAJE hasta la herramienta. La columna existe, el código que la escribe y la expone está en el repo, pero comprobar que `musubi_fleet_list` la muestre para cada máquina es una consulta AL CEREBRO CENTRAL, y el MCP de esta sesión es el cerebro LOCAL (su `musubi_fleet_list` devuelve la flota vacía, que es correcto: acá no hay flota). Queda como el único paso pendiente, y es una lectura, no un despliegue. **LA OTRA MITAD DE ESTA FILA NO SE TOCÓ**: sigue faltando el agente nuevo en `davantis-1` —el del alcance de Windows— y eso no se puede verificar desde acá. **2026-09-16 · LA CADENA ENTERA VERIFICADA, ESLABÓN POR ESLABÓN.** (1) El servidor corre el esquema **57** —medido con `verificar-despliegue.sh` contra `musubi-server`, que lee el binario y el header de la base ALLÁ—, y las columnas entran antes (50 y 51). (2) `internal/memory/devices.go` las trae en `columnasDevice`. (3) `internal/mcp/methods_fleet.go` las expone en `musubi_fleet_list`, y **sólo cuando no están vacías**, que es lo correcto: un campo vacío que igual sale se lee como un hecho. (4) Y el eslabón que no se puede fingir: `verificar-cobertura`, que DERIVA del Prometheus del servidor, reporta estas dimensiones como **cubiertas en las tres máquinas Tier A** y las declara como límite estructural sólo en `altura-db`, que es Tier B y no corre agente. Una dimensión no puede figurar cubierta si su serie no existe. **Para A116**: `devices.servicios_omitidos` (migración 51) existe, y la serie `musubi_fleet_device_services_omitted` la consume `InventarioDeServiciosIncompleto` con `> 0`, `for: 1h` y las mismas exclusiones. **De las dos cosas que esta fila mandaba desplegar, la del cerebro está hecha.** Queda la otra, que no se puede verificar desde acá: el agente nuevo en `davantis-1`, el del alcance de Windows. | **gio** — falta el agente nuevo en `davantis-1` (el del alcance de Windows) |
| A117 | **Faltan dos menores del respaldo off-host: que registre identidades cuando haya `principals.yaml`, y una copia huérfana del guion que puede envejecer en silencio** (el respaldo en sí quedó verificado el 2026-09-16, y en el camino aparecieron un binario que no podía respaldar su propia base y una unidad cuyo `ExecStart` apuntaba a un archivo sin bit de ejecución) | **2026-09-16 · CERRADO.** Primero, dos correcciones al diagnostico del 2026-09-08, las dos medidas: (a) los respaldos NO estaban donde el cabo miraba — van junto a la base (`filepath.Dir(e.path)/backups`), o sea `~/musubi/.musubi/backups`, no `~/.musubi/backups`; habia tres, el mas nuevo del 2026-09-11, no uno de 44 dias. (b) Los dos checks del doctor YA eran honestos: `checkOffhostBackup` y `checkSnapshotLocal` devuelven `Unmeasured: true` con el comentario «no se afirma un 'ok' verde (seria mentir)». Lo que faltaba no era codigo del doctor: era operativo. **EL DEFECTO REAL ERA PEOR QUE LO ESCRITO**: los snapshots vivian EN EL MISMO DISCO que la base que respaldaban —lo que el propio `musubi-backup.sh` llama «no es DR»— y no habia timer que los produjera: los dejo el auto-heal del doctor por casualidad. **HALLAZGO 1, QUE BLOQUEABA TODO: el binario instalado NO PODIA RESPALDAR SU PROPIA BASE.** `0.140.1-flota.f9be15a` llega al esquema v53 y la base esta en v57; `musubi backup` usa VACUUM INTO y necesita abrir para escritura, asi que fallaba con «el esquema de la base es mas nuevo que este binario». Instalar el timer sin ver esto habria dejado un timer que falla todas las noches. **HALLAZGO 2, QUE EXPLICA EL 1: `musubi update` estaba roto.** El binario instalado era un BUILD LOCAL (formato `0.140.1-flota.<commit>`, el que estampa `construir.sh`), no un release, asi que no traia clave publica y contestaba «FIRMA INVALIDA: este binario no trae una clave publica de release valida (0 bytes)». O sea: quedo seis versiones de esquema atras **porque nadie podia actualizarlo**. Se reemplazo por el release oficial **v0.141.0** con la cadena completa: firma ed25519 del `manifest.json` validada contra la clave publica del workflow, y sha256 del binario identico en el manifiesto, en su `.sha256` y en el archivo. El anterior quedo en `~/.local/bin/musubi.respaldo-0.140.1-flota.f9be15a`. **HALLAZGO 3, Y ES EL QUE DEJA GUARDA EN EL REPO: la unidad apuntaba a un archivo que no se podia ejecutar.** `deploy/systemd/musubi-respaldo-local.service` declara `ExecStart=@REPO@/deploy/musubi-backup.sh` y ese guion estaba en **100644** en el indice de git: `status=203/EXEC`. La primera vez lo esquive copiando el guion a `~/.local/bin` —un arreglo que vive en UNA maquina y no en el repo—; la segunda lo arregle donde corresponde, con `git update-index --chmod=+x`. Queda custodiado por `TestTodoExecStartDeLasUnidadesApuntaAAlgoEjecutable` (`internal/mcp/despliegue_unidades_test.go`), que deriva el modo del **indice de git** —no del disco, que en una maquina puede tener un bit que ningun commit lleva— y exige 100755 a todo `ExecStart=` que apunte adentro del repo. Sabotaje corrido con el arnes: apuntar el `ExecStart` a un `.yml` del repo la pone ROJA nombrando el archivo y su modo. **Y ESE MATIZ NO ES TEORICO**: al medirlo se vio que el checkout principal de esta maquina tenia el `+x` **suelto en el disco y sin commitear** (`git status` lo reporta como modificado), o sea que el timer de esta noche andaba por un bit que no estaba en ningun commit y que cualquier `git restore` se llevaba puesto. El unico `.sh` de `deploy/` que queda en 100644 es `lib-agente-windows.sh`, y es correcto: se hace `source`, nunca es un `ExecStart`. **UN ERROR DE METODO QUE VALE ANOTAR**: arranque construyendo unidades propias (`musubi-backup.{service,timer}`) sin mirar que el repo YA TRAIA `deploy/systemd/musubi-respaldo-local.{service,timer}` — con su horario, su `Persistent=true` y su decision de local-only escrita en un comentario. Las mias se borraron y se instalo la del repo. Lo que se agrega a la unidad oficial son dos lineas y nada mas: `MUSUBI_HOME` y un `EnvironmentFile=-%h/.config/musubi-respaldo.env` (modo 600) con `BACKUP_REMOTE=musubi-server:/home/musubi/backups-davantis`, `BACKUP_METHOD=rsync`, `BACKUP_RETENTION_DAYS=14` y `MUSUBI_BIN` — el destino es «una decision de quien tenga donde», que es exactamente lo que el comentario de la unidad dice. Timer a las 03:15 con `RandomizedDelaySec=10m` y `Persistent=true`; proximo disparo verificado. **VERIFICADO**: disparado a mano da `Result=success` / exit 0; **6 snapshots (177 MB) estan en `musubi-server` con sha256 comparado uno por uno en los dos lados** —incluido el de julio, copiado ANTES de que la retencion de 14 dias se lo llevara, que por eso esta off-host y ya no en local—; el doctor paso de «sin registro de backup off-host» a `✓ offhost_backup — ultimo backup off-host hace 0s` y `✓ snapshot_local`; y el `user_version` de la base fue 57 antes y 57 despues de cada operacion, o sea que nada de esto la migro. **Es la primera copia de la memoria de este proyecto que existe fuera de este disco.** **PENDIENTES MENORES**: (1) el guion avisa «no hay principals.yaml (modo legacy de un solo bearer): el backup NO lleva registro de identidades»; (2) quedo huerfana la copia `~/.local/bin/musubi-backup` del intento descartado — identica al guion del repo y sin que ninguna unidad la nombre, o sea un duplicado que puede envejecer en silencio. | sin asignar — faltan los dos menores que la celda de al lado nombra: que el respaldo registre identidades cuando haya `principals.yaml`, y borrar la copia huérfana `~/.local/bin/musubi-backup` |
| A135 | **Seis bordes chicos que A131 midió y dejó sin guarda, todos con exposición 0** | (1) Un `horas` negativo en las tools de ventana cae en la default de 24 h sin aviso (T8). (2) `formasDisfrazadas` (internal/mcp) usa dos blancos escritos a mano en vez de los 25 de `unicode.IsSpace` que T7 derivó en internal/fleet (T7). (3) `fleet_http.go` tiene cuatro `avisarUnaVez` sin tabla de rearme —`no_puede_preguntar`, `servicios_error`, `token_fuente_rara` y `token_no_rotable`— fuera del tema de políticas (T5). (4) `parsearExecAllow` guarda las claves recortadas en un mapa, así que dos claves de `principals.yaml` que sólo difieren en los bordes se pisan según el orden del mapa (T3; no se midió porque leer `principals.yaml` es del usuario). (5) La tabla del cooldown no provoca una falla DESPUÉS del transporte (`GuardarResultado` en Tier B) (T4). (6) Ninguna prueba pasa `/metrics` por el parser de Prometheus, así que un lector más permisivo que el scrape podría certificar una serie ilegible (T6). | sin asignar |
| A140 | **El actualizador de Windows sirve el binario del commit pedido y el cambiador de otra carpeta, y no dice de dónde salió cada uno** | `deploy/actualizar-agente-windows.sh` compila `musubi.exe` en un árbol limpio del commit que se le pasa, pero copia `cambiar-agente.cmd` de `$REPO` (`cp "$REPO/deploy/cambiar-agente.cmd"`), y `$REPO` sale de `MUSUBI_REPO` o de la carpeta donde vive el guion. El paso 1 imprime el commit del binario y nada más. **Pasó el 2026-09-29, con gio y con `davantis-1`:** se pidió `b14bff87` y el guion corrió desde un árbol en `3fe9f71c`. Las dos máquinas recibieron el binario de `b14bff87` con el cambiador de `3fe9f71c` (8035 bytes, el de `3fe9f71c`; el de `b14bff87` tiene 7753). Esa mezcla fue justo la que anduvo: el cambiador de `b14bff87` todavía leía el lanzador sin la barra (A137), y con él las dos habrían vuelto atrás. El peligro es la mezcla al revés, la que avisa el cierre de A137: un árbol viejo le sirve el cambiador roto a un commit que ya lo tiene arreglado. **Lo mínimo es que el guion diga de qué commit salió cada archivo que sirve.** Si el cambiador tiene que salir del mismo árbol que el binario es otra decisión: esta vez, sacarlo de ahí habría roto la actualización. | sin asignar |
| A144 | **Pasar archivos por la flota: el cerebro y el agente están, falta instalar el agente, y una máquina con cuatro ojos no puede recibir ni mandar archivos** | La C1 (2026-12-23, decisiones 4c-1 a 4c-5 del dueño) dejó en el cerebro la carpeta fija, el tope de 100 MB, `files:put` y `files:get` separados, la regla de consentimiento de la consola y los dos candados (`musubi fleet-caps` dentro del server). La C2 (2026-12-23) le enseñó al agente a atender `musubi:archivo:*` (`internal/fleet/entrega`) y subió `buildid.Capver` a 5. **Pero los agentes instalados declaran 4 hasta que se los reinstale**: el cerebro exige `CapverArchivos` (5), así que en esas máquinas toda transferencia se rechaza antes de guardar nada. Y **cuatro ojos no tiene camino para archivos**: una máquina que los exige rechaza la transferencia en vez de saltearlos, cerrado ante la duda. | sin asignar — la sigue la etapa 4c del panel de la flota: C3 es instalar el agente máquina por máquina; cuatro ojos para archivos, sin fecha |

## 2 · Decisiones de NO hacer (revisables, no pendientes)

| # | Qué | Por qué no |
|---|---|---|
| B1 | **`gopsutil`** | Daría los tres OS de una y sería la **7ª dependencia directa** de un repo que tiene 6 y un `observability.go` escrito a propósito con «cero dependencias nuevas». Se prefirió el seam + un colector honesto por OS. **Se revisa si aparece un cuarto OS.** |
| B2 | **Selectores por tag en los grants** | Sólo `["*"]` o nombres. Agrupar por tag es tentador y **no hay todavía un caso real** que lo pida. Entra cuando lo haya, con su prueba. **Se revisa cuando aparezca el primer caso real que pida agrupar por tag.** |
| B3 | **Tools para administrar los grants por red** | Las concesiones se editan en `principals.yaml`, que ya recarga en caliente (≤10 s). Una tool para **otorgarse capacidades a uno mismo** por la red merece más cuidado que un slice de fundación. **Se revisa si editar `principals.yaml` a mano deja de alcanzar: más de un operador, o una máquina sin acceso al archivo.** |
| B4 | **Métricas por proceso y por interfaz de red** | El agregado del host primero. El detalle, cuando haya una pregunta que lo pida. **Se revisa cuando haya una pregunta concreta que el agregado del host no conteste.** |
| B5 | **Tabla de series temporales en SQLite** | Musubi guarda el **presente**; la historia la guarda Prometheus. 40 máquinas cada 30 s son 115.000 filas diarias que nadie consulta salvo para graficar. **Se revisa si aparece una consulta de historia que Prometheus no pueda contestar.** |
| B6 | **Relay público por default** | Sólo por device marcado (acceso híbrido). **Se revisa si marcar device por device se vuelve inmanejable.** |
| B7 | **Condiciones de política como EXPRESIÓN** | El `when:` es un enum acotado sobre los campos de la muestra, no un mini-lenguaje. Un evaluador de expresiones que decide qué comando correr en una máquina ajena es una superficie que no se justifica todavía. **Se revisa cuando haga falta una condición compuesta real** (p. ej. «disco bajo Y uptime alto»), no antes. |
| B8 | **Acciones de política que no sean un comando** | Nada de webhooks ni de «apagar la máquina» como primitiva: todo lo que hace una política es *un exec que ya podrías haber hecho a mano*, con la autoridad de alguien y en la misma bitácora. Cada acción nueva es un camino de autoridad nuevo que habría que compuertar por separado. **Se revisa si aparece un caso que el exec no cubra.** |
| B19 | **Unificar los dos formatos de fecha de la base** (era A61) | La nota de A61 decía «nueve consultas de recall». **Se midió el 2026-09-01 y son 67 usos de `CURRENT_TIMESTAMP` en 17 archivos** contra 51 de `time.RFC3339`: no es un slice, es tocar la capa de memoria entera —el núcleo del producto, no de la flota—. Y del otro lado, el riesgo REAL es una consulta que CRUCE las dos familias de tabla, y hoy hay **exactamente una**: `contexto.go`, ya contenida (constante con nombre, parseo dual, prueba con la hora fijada). Cambiar 67 lugares del núcleo para cerrar un riesgo con un solo punto de contacto ya custodiado es un mal negocio. **Lo que sí se hizo**: clavar las DOS suposiciones sobre el driver de las que depende la contención —que `CURRENT_TIMESTAMP` escribe `YYYY-MM-DD HH:MM:SS` (preguntado con un GLOB DENTRO de SQLite, para que el driver no se entrometa) y que al LEER devuelve RFC3339—, porque si el driver cambia el síntoma no es un error sino una ventana vacía, y un vacío se lee como «no había nada escrito ese día». **Se revisa si aparece una SEGUNDA consulta que cruce las dos familias**: ahí deja de ser un caso aislado. **Renumerado el 2026-09-02**: entró como `B13` el 2026-09-01 con el número ya ocupado dos veces, y fue el último de los tres en llegar. |
| B12 | **Verificar el `rustdesk_id` contra el relay** | Era el plan de A13 y **no es viable ni serviría**: hbbs (el relay OSS) no expone API para eso —habría que hablarle su protobuf, o sea reimplementar medio cliente— y aunque la expusiera sólo diría qué CONEXIÓN reclama ese id ahora, no cuál de nuestras máquinas es. Se cerró A13 por el otro lado: detectando la COLISIÓN, que es la firma del ataque y además el caso benigno frecuente (imágenes clonadas). **Queda sin cubrir** una máquina que declare un id que no colisiona con ninguna de las nuestras; de ésa se ve que el id CAMBIÓ. **Se revisa si RustDesk Pro o un hbbs con API entran en el despliegue.** |
| B10 | **Grabación del contenido de una sesión de shell** | Misma decisión legal que A14 (grabación de pantalla) y mismo dueño: nadie. `SesionShell` no tiene dónde guardarlo, y hay una prueba de FORMA que custodia esa ausencia — la única manera de proteger algo que no existe. **Se revisa si alguien toma la decisión, no antes.** |
| B13 | **El watchdog externo del dead-man's switch: una mitad hecha, y la otra vigila desde adentro del cajón** | **2026-09-04 — ESTA FILA ESTABA DESACTUALIZADA EN LAS DOS MITADES, Y NO SE CIERRA POR LA SEGUNDA.** Se reescribe en su lugar en vez de pasarla a cerrados, porque nombra DOS latidos y sólo uno está resuelto. **MITAD 1 — Alertmanager: HECHA, y no era una decisión de no hacerla.** Alguien montó el watchdog externo y no cerró el cabo. Medido en `musubi-server` el 2026-09-04: `alertmanager_notifications_total{integration="webhook"}` = **376** con `alertmanager_notifications_failed_total{integration="webhook"}` = **0**, los dos archivos de secretos presentes, y la ruta del latido entregando cada 5 min. **No es frágil**, y eso lo corroboró musubi-2c con cuatro eslabones que conviene dejar escritos: (a) `deploy/prometheus/alertmanager.yml` ya declara `receiver: 'watchdog'` **en el repo**, así que `preparar.sh` PRESERVA el estado bueno en cada despliegue en vez de pisarlo; (b) `TestElDeadMansSwitchTieneSuPropiaRutaYReceptor` prohíbe que la ruta se borre o caiga al receptor por defecto; (c) esa guarda acepta `watchdog` **O** `null` a propósito y **no se fija en `watchdog`**, porque el repo es un producto y alguien que despliegue Musubi sin endpoint externo tiene que poder declararlo — volver a `null` es una palabra y está deliberadamente sin candado; (d) `CadenaDeAlertasFallando` agrupa `sum by(integration)` **sin filtrar**, así que si la URL del watchdog se rompe la regla dispara: la cadena se vigila a sí misma en ese punto. **MITAD 2 — `alerter.py`: CONFIGURADA, FUNCIONANDO, Y APUNTANDO ADENTRO. Es lo único que queda abierto.** La fila decía «`HEARTBEAT_URL` está vacía»; también es falso — está puesta (78 caracteres) y `alerter.py` la usa de verdad. Lo que la desarma no es la ausencia de la variable sino su **HOST**: apunta a `100.79.126.62:3011`, que es **la IP tailnet de la propia `musubi-server`** (un `uptime-kuma` bindeado sólo a esa IP, en esa misma máquina). O sea que el segundo dead-man's switch le late a un servicio que corre ADENTRO de la máquina que tiene que vigilar. Cubre «`alerter.py` se murió y la máquina sigue viva»; **NO cubre lo que esta misma fila nombra con todas las letras** —«si el cerebro entero muere, nadie afuera se entera»—, porque Kuma se muere con la máquina. Tampoco cubre un corte de luz, y con los **quince apagones sucios de A79** eso no es hipotético. **EL REPO YA TENÍA LA PISTA ESCRITA Y NADIE LA HABÍA CONECTADO CON ESTA FILA**: `deploy/verificar-despliegue.sh` lo dice dos veces —«la cadena no vuelve y el watchdog externo tampoco, **porque el watchdog vive adentro de la misma máquina que se apagó**»— una en la comprobación del linger y otra en la de `podman-restart` rootless. **La condición de la fila SÍ se cumple en lo suyo**: los identificadores de los dos checks son distintos, así que un latido no tapa la muerte del otro. **SE CIERRA el día que ese segundo ping salga del host** (un check gratis en Healthchecks.io alcanza; no hace falta un servicio nuevo). Hasta entonces la decisión que queda es no moverlo, y ahora está dicha con su costo exacto en vez de con uno equivocado. **CONSERVA el B13** (ver el historial de renumeración abajo): `deploy/docker/README.md` §② ya lo cita, y una referencia desde otro archivo no se arregla renumerando acá. **Nota de método**: esta fila se escribió con lo MEDIDO en el servidor, no con lo que decía el registro; las tres afirmaciones que se corrigen —el watchdog no existe, la variable está vacía, nadie afuera se entera— llevaban días siendo falsas y ninguna daba error, que es la misma forma que el barrido adversario encontró dieciséis veces en el código. **Se revisa el día que haya un host AFUERA de la máquina vigilada donde correr el watchdog.** |
| B20 | **Cuál de los cinco sistemas de monitoreo manda** (era A33) | **Decidido por gio el 2026-08-29: `Prometheus + Alertmanager` es el autoritativo para ALERTAR.** Es donde ya viven todas las reglas de Musubi —host, servicios, políticas, empuje y las tres nuevas de rendimiento—, cada una con su sección de runbook. **Consecuencias declaradas, para que no haya que volver a deducirlas:** (a) **OpenObserve queda sólo como almacén de la vista del CRM**, no como origen de alertas — así que `collect-infra.sh` sigue corriendo hasta que esa vista lea de Prometheus, aunque su DATO sea redundante campo por campo con el del agente; (b) **`alerter.py` + WhatsApp se apagan o se reducen a lo que Prometheus no cubra** — hoy duplica la alerta de disco ≥85 %, que es el mismo trabajo hecho dos veces; (c) ~~**Uptime Kuma y UptimeRobot quedan como respaldo declarado** para la muerte total del host~~ **— ESTA CONSECUENCIA QUEDÓ VIEJA, y medida el 2026-09-04 las dos mitades no se sostienen.** `Uptime Kuma` **corre EN musubi-server** (uid 1001, bindeado a su propia IP tailnet en el 3011): no puede avisar la muerte de la máquina en la que vive. Y de `UptimeRobot` **no hay una sola línea de configuración** —ni en el repo, ni en `~/monitoring`, ni en `~/musubi-prometheus`, ni en `/etc/musubi`—: existe únicamente como una afirmación en un comentario de `alerter.py:266` («la muerte total del server la cubre UptimeRobot aparte»). Es un SaaS, así que puede estar configurado en el tablero web de gio, que desde acá no se ve — pero entonces nadie de este lado puede comprobarlo, y una cobertura que no se puede medir no es una cobertura declarada, es una esperanza. **Lo que SÍ cubre hoy la muerte total del host es otra cosa, y apareció después de escribir esta fila**: el watchdog de Alertmanager hacia **hc-ping.com** (B13 mitad 1), medido con 376 entregas y 0 fallos. Si la máquina muere, Alertmanager deja de pingear y Healthchecks lo grita — con la salvedad honesta de que el período de gracia de ese check vive en el tablero de Healthchecks y desde acá tampoco se ve; lo que sí se midió es que el ping sale cada 5 min (`repeat_interval: 5m`). O sea: el agujero que esta consecuencia nombraba está tapado, pero por un mecanismo distinto del que ella nombra, y los dos que nombra no sirven para eso; (d) **se desbloquean A32 y A36**, que esperaban esta decisión para no agrandar el problema. **Esta fila ERA A33** —el mismo commit (`defb268`) borró aquella y creó ésta el 2026-08-29—, y hasta el 2026-09-02 esa conversión no estaba escrita en ningún lado: dos citas de A33 quedaron apuntando a un número sin fila, que es exactamente lo que la regla 2 prohíbe. **Renumerada de `B14` a `B20`** el 2026-09-02, porque `B14` ya era de la fila de abajo desde el 2026-08-27. **Sigue decidido.** **Se revisa si alguno de los otros cuatro sistemas vuelve a alertar por su cuenta, o si gio cambia el autoritativo.** |
| B11 | **Reconectar a una sesión de shell viva** | Si el relay se corta, la sesión MUERE: no queda un proceso huérfano esperando que alguien vuelva. Reconectar sale caro (hay que retener la salida de un cliente ausente, con todo lo que eso implica para la contrapresión) y su beneficio es comodidad. **Se revisa si las desconexiones resultan frecuentes en uso real.** |
| B17 | **«Flota» significa dos cosas distintas en el mismo servidor** | La sección **Flota** del CRM inventaría *bots, puentes y servicios*, publicada a mano con `flota publicar` y leída de un archivo. La **flota** de Musubi son *máquinas midiéndose solas*. Comparten nombre y no comparten nada más, así que en algún momento alguien va a mirar una creyendo que es la otra. **No se renombra todavía** porque tocar la barra lateral del CRM es decisión de gio y el costo de la confusión hoy es bajo (un solo usuario, que sabe la diferencia). **Se revisa el día que alguien más use el CRM.** |
| B18 | **Probar contra un `sshd` con PAM, contraseñas o `ForceCommand`** | El `sshd` de S7b corre **sin root y sin PAM a propósito** —es lo que permite levantarlo sin instalar nada— así que esa rama queda sin ejercitar. Musubi nunca manda contraseñas (`BatchMode=yes`), y `ForceCommand` rompería cualquier RMM por igual. **Se revisa si aparece un host que las exija.** **Renumerada el 2026-09-02, y cediendo el número siendo la primera que lo tuvo** (2026-08-27): el `B13` se lo queda el watchdog externo porque `deploy/docker/README.md` ya lo cita así, y romper una cita desde otro archivo para respetar el orden de llegada sería cambiar un problema chico por uno peor. |
| B14 | **Probar contra un host REMOTO de verdad** | S7b fue loopback: sin latencia, sin MTU, sin cortes de red a mitad de una shell. Lo que sí cubre —`-tt`, host key, puerto, pty, cierre— no depende de la distancia. **Se revisa cuando haya un Tier B real enrolado.** **CONSERVA el B14** por orden de llegada (2026-08-27); la fila de monitoreo, que lo duplicaba desde el 2026-08-29, pasó a B20. |
| B15 | **Otras implementaciones de servidor SSH** | dropbear, el `sshd` de un router, el OpenSSH de Windows. Todas hablan el mismo protocolo pero difieren en `AcceptEnv` y en la shell de login, que es justo donde apareció el `--` de más. **Se revisa cuando entre el primer aparato que no sea OpenSSH de Linux.** |
| B16 | **`exec` en Tier C** | La matriz de S1 no se lo concede y sigue sin concedérselo: en Android depende de que ADB esté habilitado, y prometerlo al enrolar sería mentir. Un móvil da métricas y (con S8b) pantalla; una shell no. **Se revisa si aparece una flota de Androids con ADB garantizado por MDM.** |
| B21 | **Las fases del `proposal.md` y las de este registro no se renumeran: se declara el mapa** | `specs/control-de-flota/proposal.md` numera **Fase 0** (S1-S3), **Fase 1** (S4-S6), **Fase 2** (S7-S9) y **Fase 3** (S10 · alertas y políticas). Este registro, en cambio, dio por «**FASE 1 COMPLETA**» recién con S1…S9 y por «**FASE 2 COMPLETA**» con S10, y de ahí siguió con **fase 4** (servicios) y **fase 5** (lo cognitivo). O sea que las dos numeraciones **dicen cosas distintas con las mismas palabras**, y **«fase 3» no aparece en ningún archivo del repo**: no es que falte, es que nunca se usó. Los specs de cada slice siguen la del proposal (`flota-registro-dispositivos` = Fase 0, `flota-telemetria-del-host` = Fase 1, `flota-tier-b-protocolo` = Fase 2), así que renumerar cualquiera de los dos lados **desactualiza archivos que hoy son correctos por dentro** y que se citan entre sí. El mapa, que es lo único que faltaba: **proposal 0+1+2 → «fase 1» del registro · proposal 3 (S10) → «fase 2» del registro · fase 4 y fase 5 son posteriores al proposal y no tienen equivalente ahí**. **Se revisa si alguien que no escribió el track tiene que leer el proposal como plan vigente, o si se abre una fase nueva**: ahí conviene un solo esquema y el costo de renumerar ya está pago. |
| B9 | **Alertas por-tenant** | Las reglas de flota se evalúan sobre las series que la credencial del scrape puede ver, así que un despliegue con varios tenants necesitaría un Prometheus (o un principal) por tenant. Hoy hay uno. **Se revisa el día que dos tenants compartan cerebro y no quieran compartir alertas.** |

## 3 · Cerrado en este track (para no volver a abrirlo por olvido)

**2026-10-01 · A143 CERRADO — LA PRUEBA DEL RECLAMO DE LA PIZARRA TAMBIÉN MEDÍA, A LO QUE PARECE, LA DISPONIBILIDAD; AHORA EL ORDEN LO FIJA LA PRUEBA, COMO EN A142.**

`TestClaimWorkUnitConcurrentNoDoubleClaim` es la primera de las dos vecinas que A142 dejó afuera. Según aquel recuento, cayó una vez, en `test-cross (windows-latest)`: el 2026-09-21, en el primer intento de la corrida 35609040205 (`fix/embebedor-tras-ingest`, 459bdf51), siete de las ocho goroutines volvieron con `error al reclamar unidad: database is locked (5) (SQLITE_BUSY)` y la prueba tardó 39,19 s. Se relanzó y pasó, así que no figura como fallida. La prueba existe desde julio y el recuento empieza el 2026-09-08: lo de antes no se miró.

**Lo que se ve de producción no muestra un defecto.** La elección de la unidad y el reclamo son una sola sentencia en autocommit, `UPDATE … WHERE id = (SELECT … LIMIT 1) RETURNING`: la unidad se elige adentro, con el lock de escritura tomado, y si la sentencia choca con otro escritor espera hasta 5 s, lo que dura el `busy_timeout`. Antes corre un SELECT corto que busca unidades agotadas, y sólo si encuentra alguna escribe. La prueba eran ocho goroutines que reclamaban veinte unidades en bucle, y cualquier error la ponía en rojo. Alcanzaba con que un reclamo se quedara sin turno más de 5 s: es la inanición de A134 y de A142. Es una inferencia, porque el registro sólo muestra el código y la duración. Y la prueba no tenía sabotajes: nunca se había comprobado que cayera por el doble reclamo que nombra.

**Lo que se hizo.** Se reescribió en su lugar, con el mismo nombre, alrededor de una compuerta:
- A es otro escritor: abre una transacción y escribe sobre el lote. Así toma el lock sin depender de `_txlock=immediate`, que ya custodia X1.
- Dos reclamos, b1 y b2, van por el camino público, `ClaimWorkUnit`, desde dos goroutines. Mientras A no confirme, ninguno puede terminar: ni bien, porque no tiene el lock, ni mal, porque lo espera. La prueba mira una ventana de 300 ms.
- A confirma, y recién ahí terminan los dos.

La compuerta se pasa dos veces, con los mismos b1 y b2, y lo que cambia es lo que escribe A:
- En la primera, A no cambia nada. Con las veinte unidades libres, b1 y b2 se llevan una cada uno, y no la misma.
- En la segunda, A reclama para sí las dieciocho que quedan libres y agrega una unidad al lote, como `SumarAlLote`, en la misma transacción. Cuando A confirma, la nueva es la única libre: uno de los dos se la lleva y el otro vuelve sin nada.
- Al final A devuelve las dieciocho libres, sin dueño, sin lease y con los intentos en cero, como lo hace `ReopenWorkUnit` con una fallida, y el lote se vacía en secuencia: cada una de las veintiuna unidades sale una sola vez, y un reclamo más vuelve sin unidad y sin error.

La segunda compuerta es la que mira la garantía de frente. Mientras A escribe, nadie de afuera ve la unidad nueva, así que una elección hecha fuera del lock no puede dar con ella, elija como elija:
- Si eligió una de las dieciocho y la actualiza por id, se la pisa a A: ROBO.
- Si vuelve a mirar antes de escribir, o no eligió ninguna, la nueva queda sin dueño: NADIE.
- Como b1 y b2 ya tienen una cada uno, un reclamo que vuelva a llevarse la suya, o que informe la que ya tenía en vez de la que escribió, cae como RE-RECLAMO.
- Que se la lleven los dos es el DOBLE RECLAMO.

Cada salida tiene su propio mensaje, y dice de quién era la unidad. Pasa la elección de afuera que, cuando pierde, vuelve a elegir —adentro del lock o con un SELECT nuevo—, y ésa no es un defecto si no se rinde mientras quede una libre. La que se rinde después de perder dos veces también pasa, porque hay una sola libre en disputa: está entre los límites. Y lo que A cuenta al reclamar —tienen que quedar dieciocho libres— caza además un reclamo de la primera compuerta que se lleve más de una.

A reclama como `AwardWorkUnit`, la adjudicación de la subasta: estado, dueño, lease, latido, intento, token y la hora del cambio, sin bitácora. Una reclamada sin dueño, o con el latido más nuevo que la hora del cambio, es un estado que la API no produce, y un filtro de elegibles que la rescatara pondría la prueba en rojo sin ser un defecto:
- Con la versión anterior de A, que no escribía el dueño, el filtro que rescata las reclamadas sin dueño la ponía en rojo 10 de 10. Escribiéndolo, queda en verde las diez veces.
- Sin la hora del cambio, el que rescata las de latido más nuevo la ponía en rojo por reloj, cuando cambiaba el segundo entre el alta del lote y la escritura de A: 18 de 40, medido por el juez de sabotajes. Escribiéndola, 0 de 20.

Una reclamada sin bitácora, en cambio, la deja `AwardWorkUnit`, y un filtro que la rescate sí es un defecto: se lleva una unidad adjudicada con el lease vigente. Esta prueba lo caza 10 de 10, y por eso A no escribe la bitácora. No lo cazaba la vieja ni lo caza ninguna otra prueba de la pizarra.

**La forma la fijó la revisión adversaria, en tres vueltas.**
- El primer intento tenía sólo la primera compuerta, y el debate `4449ae3d` lo rechazó 2 a 1. Cazaba el doble reclamo nada más que si los dos reclamos elegían la misma unidad. Con la elección hecha fuera del lock, pero al azar, b1 y b2 casi siempre se llevaban unidades distintas: dos jueces midieron la prueba en rojo entre 1 y 3 veces de 30, contra 30 de 30 de la prueba vieja.
- El segundo vaciaba el lote hasta dejar una sola libre y la hacía disputar por dos reclamos con el mismo nombre. El debate `707837ff` también lo rechazó. Cazaba el azar y la elección según el nombre del agente, pero no la elección según el turno de llegada ni según cuántos reclamos hay en vuelo: los dos reclamos eligen corridos, uno se lleva la última y el otro vuelve sin nada, que era justo lo que la prueba esperaba. El juez de sabotajes las midió en verde las diez veces. La de «en vuelo» no la caza ninguna otra prueba que reclame, porque en secuencia nunca hay otro reclamo en vuelo. Y una elección de afuera que vuelve a mirar antes de escribir nunca se lleva una unidad ajena: su defecto es volver sin nada habiendo libres, y con una sola libre en disputa eso también era lo esperado.
- La reposición cierra las dos clases a la vez, porque la única libre después de la compuerta no existía en lo que se veía mientras A escribía. La propuso el juez de sabotajes; el de correctitud la midió por su cuenta, y el de contrato midió un híbrido propio armado desde ella.

El orden lo fija la prueba y no la carga. Con el DSN sano pasó 120 de 120: 30 seguidas, 60 con `-cpu=1,2` (30 con GOMAXPROCS en 1 y 30 en 2) y 30 con la máquina cargada, con un proceso quemando CPU en cada uno de los doce núcleos lógicos. En reposo, cada corrida tardó entre 0,69 y 1,04 s; con la máquina cargada, entre 0,74 y 1,39 s.

**Y ahora tiene diez sabotajes.** Los nueve primeros cambian cómo elige el reclamo, y el último le saca la espera:
- Elegir con un SELECT aparte, por orden de seq, y actualizar por id sin volver a mirar: b1 y b2 eligen mientras A tiene el lock, los dos ven libre la misma y se la llevan los dos. Cae en la primera compuerta: «primera compuerta: DOBLE RECLAMO: b1 y b2 se llevaron la misma unidad (seq 0)…».
- El mismo SELECT aparte, eligiendo al azar, según el último byte del nombre del agente, según el turno de llegada o según cuántos reclamos hay en vuelo: en la primera compuerta eligen unidades distintas y pasan; en la segunda eligen entre las dieciocho que veían libres y le pisan a A las que eligieron: «segunda compuerta: ROBO: b2 se llevó la unidad seq 2, que A había reclamado para sí…». Son cuatro sabotajes.
- El SELECT aparte al azar, pero volviendo a mirar en el UPDATE si la elegida sigue libre: nunca se lleva una ajena, y la nueva queda sin dueño: «segunda compuerta: NADIE se llevó la unidad que agregó A (seq 20)…».
- Elegir adentro del lock, pero la segunda elegible y no la primera: con veinte libres pasa la primera compuerta; en la segunda, la nueva es la única libre y no se la lleva nadie.
- Un filtro de elegibles que deja pasar las unidades del propio agente: en la segunda compuerta, b1 y b2 vuelven a llevarse cada uno la suya: «segunda compuerta: RE-RECLAMO: b1 se llevó la unidad seq 1, que b1 tiene desde la primera compuerta…».
- Una unidad que nunca es elegible, la seq 10: pasa las dos compuertas, porque A se la lleva y la devuelve sin pasar por el reclamo, y el vaciado vuelve sin nada: «vaciado: el reclamo en secuencia volvió sin nada, con 20 de las 21 unidades reclamadas…».
- Sin `busy_timeout(5000)`, el reclamo choca con el lock de A y vuelve al instante: «primera compuerta: b2 se rindió con SQLITE_BUSY a los 0s, con el lock de A tomado…».

Los diez dieron rojo 10 de 10. Los dos que eligen al azar caen a veces antes de su salida, en la primera compuerta, cuando b1 y b2 eligen la misma unidad: el que no vuelve a mirar, como DOBLE RECLAMO; el que vuelve a mirar, porque el que pierde no reclamó nada. La elección según el turno y la de «en vuelo» necesitan un contador, y `work.go` no importa `sync/atomic`: el contador es un canal, y el mismo reemplazo lo declara al final de la función, así que esas dos directivas llevan el `de` hasta el cierre de `ClaimWorkUnit`. El juez de sabotajes había propuesto declararlas `no_mecanizable`, porque así tocaban tres sitios; con el canal entran en un solo reemplazo, y el arnés las corre como a las demás.

Los nueve que cambian la elección pisan el mismo texto de `work.go`, así que cada uno se nombra a sí mismo en su `colision_ok`, como los dos de `TestUnaUnidadReclamadaCuentaSoloConElLeaseVencido`. El décimo pisa el mismo literal del DSN que los sabotajes de X1 y de SA5 (`TestSinArranqueElLedgerEsperaAlOtroEscritor`), y el arnés lo informa como choque. Son guardas distintas sobre la misma línea, así que cada una nombra a las otras dos en su `colision_ok`. El censo suma diez sabotajes mecanizados. Y el comentario de `dsnEscribible` (database.go), que lista las pruebas que caen sin el `busy_timeout`, ahora nombra también al reclamo.

Que la prueba no depende de `_txlock=immediate` se midió a mano: con ese pragma fuera del DSN, la prueba del reclamo pasó 5 de 5, y X1, que es la que lo custodia, cayó con «B escribió con la transacción de A abierta…». Esa caída confirma que el cambio estaba aplicado.

**Límites que se conocen.**
- Bajo sabotaje, la ventana decide por reloj, pero no en todos. Un sabotaje que elige afuera podría pasar en verde la vez que las goroutines eligieran su unidad después de que A confirma, y el que le saca la espera al reclamo, la vez que llegaran después y no chocaran entre ellas. Los que cambian la elección adentro del lock caen a cualquier hora: el juez de correctitud lanzó los reclamos después de que A confirma, y cayeron igual.
- Con el DSN sano queda un solo reloj, los 5 s del `busy_timeout`. Un reclamo lo agotaría sólo si A tardara más de 4,7 s en confirmar después de la ventana, y ya no hay cola sin orden: A suelta el lock una vez por compuerta, y cada reclamo es un SELECT y un UPDATE cortos.
- Lo que esta prueba no caza, medido con los sabotajes del juez: sacar el `ORDER BY seq`; elegir con un SELECT aparte en la rama sin lote, que esta prueba no recorre; y reclamar una unidad de otro lote. No los cazaba la vieja ni los caza ninguna otra prueba de la pizarra: quedan como candidatos, sin número.
- Lo que pasa sólo con tres reclamos en vuelo, o con dos libres en disputa, porque la compuerta pone dos reclamos y una sola libre. Lo midió el juez de sabotajes con dos ejemplos. Una elección que va afuera sólo cuando hay otros dos reclamos en vuelo la cazaba la vieja, que tenía ocho goroutines, 10 de 10, y ésta no (0 de 10). Un reclamo que elige afuera y se rinde después de perder dos veces, aunque quede una libre, no lo caza ninguna de las dos: con una sola libre en disputa, rendirse es lo esperado. Ninguna otra prueba que reclame caza a ninguno de los dos. Quedan como candidatos, sin número, y con ellos un tercer reclamo en la segunda compuerta, que cazaría el primero.
- Un lease de 0 s lo caza sólo a veces, por reloj, porque hace falta que cambie el segundo entre que un reclamo escribe el lease y otro lo mira: 22 de 80, en seis corridas de los jueces y del autor, entre 1 y 7 de cada 10. La vieja también lo cazaba sólo a veces, y por lo mismo: 9 de 75, en seis corridas del juez de sabotajes, entre 0 y 4 de cada 10. En esas corridas la nueva lo cazó más seguido, pero ninguna de las dos lo caza siempre: depende del reloj. Ninguna otra prueba de la pizarra mira cuánto dura el lease. El mismo juez midió un chequeo que lo caza siempre —que después de la primera compuerta los leases de b1 y b2 sigan vigentes—, y queda como candidato, sin número.
- Que una unidad terminada o fallida vuelva a ser elegible, o que la del lease nulo deje de serlo, no lo caza esta prueba, pero sí otras de la pizarra: `TestElDeadLetterPersisteLaHistoria` y `TestUnaUnidadReclamadaSinLeaseNoQuedaTrabadaParaSiempre`.
- Tres cambios pasan en verde, y está bien, porque no son defectos para ningún estado al que se llega por la API: sacar el `LIMIT 1` de la subconsulta, que ya es escalar, y que el filtro de elegibles rescate las reclamadas sin dueño o las que tienen el latido más nuevo que la hora del cambio.

**Lo que queda afuera.** `TestX2ElDSNAbreLasTransaccionesComoEscritoras` y el valor 5000 siguen como candidatos a cabo, sin número.

**2026-09-30 · A142 CERRADO — LA PRUEBA DE LOS DOS ESCRITORES MEDÍA LA DISPONIBILIDAD, IGUAL QUE LA DEL LEDGER EN A134; AHORA EL ORDEN LO FIJA LA PRUEBA.**

`TestX1DosEscritoresConcurrentesNoSeMatan` nació con el #425 el 2026-09-09 y cayó cuatro veces, todas en `test-cross (windows-latest)` y siempre con `database is locked (5) (SQLITE_BUSY)`:
- el 2026-09-12, en el pedido de dependabot de gotreesitter 0.52.0 (corrida 34705964312), con la prueba en 13,43 s;
- el 2026-09-21, dos veces en `main`: en 259feee5 (35616877293) a los 7,52 s y en 4d28ff46 (35638073981) a los 14,61 s;
- el 2026-09-30, en el primer intento del #721 (36668183447), a los 9,39 s. Se relanzó y pasó.

El número sale de un recuento, no de una búsqueda: se revisaron todos los intentos fallidos del flujo `CI` desde el 2026-09-08, que es el único que corre las pruebas en Windows. Fueron 764 corridas y 78 intentos, incluidos los de las corridas relanzadas que terminaron en verde. Esas no figuran como fallidas —`gh run list --status failure` no las muestra— y la del #721 sólo aparece mirando los intentos. Otros tres intentos murieron por tiempo (`test timed out`), pero lo que colgaba eran otras pruebas.

**Producción estaba bien, hasta donde se puede ver.** El DSN lleva `_txlock=immediate` y `busy_timeout(5000)`. El código es 5, no el 517 de una lectora que no pudo subir a escritora, y las cuatro veces la prueba corrió más de 5 s: todo indica que una conexión esperó los 5 s enteros sin conseguir el lock. Es una inferencia: los registros sólo muestran el código y la duración, y la caída no se reprodujo acá, ni siquiera con la X1 vieja y la máquina cargada. La prueba eran dos goroutines sin orden, doce leer-y-escribir contra cuarenta altas, y alcanzaba con que una se quedara sin turno más de 5 s. Es la inanición de A134, y la prueba la contaba como el defecto que custodia.

**Lo que se hizo.** Se reescribió en su lugar, con el mismo nombre:
- A abre la transacción y lee. B escribe por el camino público, `SaveObservationTyped`, desde otra goroutine.
- Mientras A no confirme, B no puede terminar: ni bien, porque no tiene el lock, ni mal, porque lo espera. La prueba mira una ventana de 300 ms, contra una espera de 5 s.
- A escribe lo que leyó y confirma. Recién ahí termina B, y quedan las dos escrituras.

El orden lo fija la prueba y no la carga: cinco corridas seguidas tardan 0,39 a 0,40 s cada una, y la revisión la corrió 90 veces más con el DSN sano —30 seguidas, 30 con un solo procesador y 30 con la máquina cargada—, todas en verde.

**Y ahora tiene sabotajes, que antes no tenía.** Separa las dos mitades del DSN, cada una con su motivo:
- Sin `_txlock=immediate`, A nace lectora y B escribe con A adentro: «B escribió con la transacción de A abierta…».
- Sin `busy_timeout(5000)`, B choca con el lock de A y vuelve al instante: «B se rindió con SQLITE_BUSY a los …, antes de que A confirmara…».

La revisión encontró que el segundo mensaje nombraba una sola causa, y midió otras dos que caen en la misma línea: un `busy_timeout` más corto que la ventana (lo probó con 100 ms) y un camino de B que abre su transacción como lectora y la sube a escritora. Ahora el mensaje nombra las tres y dice a los cuántos milisegundos se rindió B.

Los dos sabotajes pisan el mismo literal del DSN que el de `TestSinArranqueElLedgerEsperaAlOtroEscritor`, y el arnés lo informa como choque. Son guardas distintas sobre la misma línea, así que cada prueba nombra a la otra en su `colision_ok`. El censo pasa de 1958 a 1960 sabotajes mecanizados. Y el comentario de `dsnEscribible` (database.go), que lista las pruebas que caen sin el `busy_timeout`, ahora nombra también a X1.

**Límites que se conocen.**
- Bajo sabotaje, la ventana decide por reloj: si la goroutine de B arranca después de los 300 ms, ese sabotaje puede pasar en verde esa vez.
- Con el DSN sano queda un solo reloj, los 5 s del `busy_timeout` de B. B lo agotaría sólo si A tardara más de 4,7 s en escribir y confirmar después de la ventana, y ya no hay cola sin orden: A suelta el lock una sola vez y B es el único que espera. Haría falta una máquina parada casi cinco segundos.
- Ninguna prueba fija el valor 5000. Según midió la revisión, entre unos 700 ms —el piso que pone `TestSinArranqueElLedgerEsperaAlOtroEscritor`— y 5 s no cae ninguna prueba del paquete. La X1 vieja tampoco lo veía, así que no es una regresión.

**Dos vecinas que también cayeron en Windows, y quedan afuera.** Las encontró el mismo recuento:
- `TestClaimWorkUnitConcurrentNoDoubleClaim` tiene el patrón que tenía X1: ocho goroutines en bucle contra el lock, y cualquier error la pone en rojo. El 2026-09-21, en el primer intento de la corrida 35609040205 (`fix/embebedor-tras-ingest`), siete de los ocho reclamos volvieron con `database is locked (5)` y la prueba tardó 39 s. Se relanzó y pasó, así que no figura como fallida. La prueba existe desde julio y el recuento empieza el 2026-09-08: lo de antes no se miró.
- `TestX2ElDSNAbreLasTransaccionesComoEscritoras` cayó en la misma corrida de `main` que X1 (35638073981), pero por otra cosa: al limpiar su carpeta temporal, Windows no pudo borrar `memory.db` porque seguía abierta. Cuando vence su espera de 1,5 s, X2 vuelve sin esperar a su goroutine, y lo probable es que esa conexión siguiera viva al limpiar. Es inferido: no se midió.

El valor 5000 sin fijar y estas dos vecinas quedan propuestos como cabos nuevos, sin número hasta que se decida. La del reclamo se cerró después como A143.

**Lo que no cambia.** El alta no reintenta ante SQLITE_BUSY: si dos escritores reales compitieran más de 5 s por el lock, `SaveObservationTyped` devolvería el error, igual que antes de este cambio. Qué pasa después depende del llamador: la captura de commits, por ejemplo, lo toma como transitorio y lo reintenta en la corrida siguiente (`cmd/musubi/capture.go`).

**2026-09-29 · A139 CERRADO — EL RESPALDO DE LA LAPTOP COPIABA ANTES DE QUE HUBIERA RED, Y SU HERMANO YA SABÍA ESPERAR.**

Los timers de la laptop son `Persistent=true`: si la máquina estaba apagada a la hora, corren apenas arranca. El 2026-09-29 arrancó a las 10:16:44, `musubi-comparar` y `musubi-respaldo-local` dispararon juntos a las 10:21:12, y el wifi se conectó recién a las 10:21:49:
- `musubi-comparar` vio que `musubi-server` no contestaba, esperó 42 s con la espera de red que ya tenía, y anduvo;
- el respaldo tomó el snapshot y a las 10:21:13 mandó la copia. El rsync murió con `Network is unreachable`, la unidad quedó en failed, y la copia de ese día no llegó al servidor.

Misma máquina, mismo segundo, mismo servidor. La diferencia era la espera, que `comparar-y-latir.sh` tenía y `musubi-backup.sh` no.

**Lo que se hizo:**
- `musubi-backup.sh` espera antes de mandar la copia, con la misma sonda que `comparar-y-latir.sh`: `ssh -n -o BatchMode=yes -o ConnectTimeout=5 <host> true` cada 5 s, hasta el techo.
- Sondea el host al que se va a conectar rsync, sacado del destino con la regla de rsync. Va tal cual, con el alias y el usuario si los lleva, así que la sonda pasa por la misma configuración de ssh que la copia.
- Si el destino no va por ssh, no sondea y copia como siempre: rclone, cp, `rsync://`, `host::módulo`, una ruta local, o un IPv6 entre corchetes, que la regla del primer `:` partiría mal.
- Al vencerse la espera sigue igual: la copia falla con el error verdadero de rsync, por `die_offhost`, y deja `.last_offhost_error` como siempre. Una espera que fallara por su cuenta sería un segundo camino de error que nadie vigila.
- La espera vale 0 por defecto: corrido a mano, un destino caído falla rápido. La pide la unidad, con `Environment=MUSUBI_ESPERA_RED=300`, igual que `musubi-comparar`.
- `install-musubi-brain.sh` fija la huella nueva del guion en `BACKUP_SHA256`.

**Las pruebas:**
- `deploy/pruebas/respaldo-espera-la-red.sh` corre el guion de verdad con el mundo falseado. Delante del PATH van un `ssh`, un `rsync`, un `rclone`, un `date` y un `sleep` falsos que comparten un reloj en un archivo: cinco minutos de espera se prueban en un segundo, y la «red» levanta a la hora que diga cada caso.
- `TestElRespaldoEsperaLaRedAntesDeCopiar` corre ese arnés y exige una señal por cada «✓», y tantos «✓» como señales: si alguien borra un caso, el arnés sigue saliendo en 0 y ese control es lo único que lo nota. Al principio pedía una señal por bloque, y así seguía en verde con seis de los siete destinos que no se sondean y tres de los cuatro valores que no son una espera borrados, mientras quedara un caso que dijera «no aplica». Suma 17 sabotajes.
- La revisión encontró dos conductas más sin guarda, y el arnés ahora las mide. Una: la espera corre DESPUÉS del snapshot, porque la red le importa a la copia al servidor y no al respaldo local, que tiene que quedar hecho aunque la red no vuelva. Cada sonda falsa anota si la marca `.last_snapshot` ya estaba: sin eso, mudar la espera arriba del snapshot dejaba todo lo demás en verde. Dos: el aviso de la espera sale una sola vez y no una por sonda, que en cinco minutos serían sesenta líneas en el journal.
- `TestLaUnidadDeUnGuionQueSabeEsperarLaRedLePideQueEspere` cubre la otra mitad del arreglo, la línea de la unidad, que la prueba de arriba no mide porque le pasa la variable ella misma. Recorre cada unidad cuyo `ExecStart` corre un guion del repo, sin una lista escrita a mano: si el guion lee `MUSUBI_ESPERA_RED`, la unidad tiene que pedirla como un entero mayor que cero, que es lo único que el guion toma.
- La revisión le encontró dos huecos a esa guarda:
  - leía sólo los dígitos del principio, y daba `300s` por buena con un guion que así no espera nada;
  - tomaba la primera `Environment=`, y systemd aplica la última. Una segunda línea en 0 debajo de la de 300, un `Environment=` vacío, que borra todo lo anterior, o un `UnsetEnvironment=` la dejaban en verde.
- Ahora lee la unidad como systemd: sin la sangría, sin los espacios alrededor del `=`, y con `;` también como comentario. Y la variable se nombra UNA sola vez en `[Service]`: una segunda mención es rojo, sin modelar cuál gana, así que no hay una lista de formas que se quede corta. Lo único que la pisa sin nombrarla, el `Environment=` vacío, se mira aparte.
- Suma 4 sabotajes: el 0, `300s`, la segunda línea en 0 y el `Environment=` vacío. La otra dirección queda en verde: la línea entre comillas, y la línea con sangría y espacios alrededor del `=`, que para systemd son la misma.
- Los 21 sabotajes dan ROJO en el arnés, cada uno con su motivo.

**Lo que no se salva, y está bien.** El 2026-09-21 a las 03:25:44 el respaldo murió con `Connection timed out`, sin arranque de por medio: la red no llegaba a ningún lado desde antes de la 01:00 hasta las 05:15. Ninguna espera razonable salva cuatro horas. Ese caso sigue fallando, y se ve por el camino de siempre.

**Límites que se conocen, y no son un cabo.** Valen igual para `comparar-y-latir.sh`, que tiene la misma espera:
- Un valor que no es un entero, como `300s` o `5m`, apaga la espera sin decirlo: el guion lo compara con `-gt 0` y descarta el error. La guarda lo caza en las unidades del repo, pero no donde ella no mira: un drop-in, o, en el respaldo, `~/.config/musubi-respaldo.env`, cuyas variables le ganan a `Environment=`. El arnés deja escrita esa conducta: con `300s` no espera.
- `ConnectTimeout=5` corta la conexión y el intercambio de claves, no lo que viene después. Una sonda que se cuelga ya conectada dura hasta unos 15 minutos si el otro lado deja de contestar: en Debian y Ubuntu, `BatchMode=yes` pone `ServerAliveInterval=300`, y ssh corta a las tres sin respuesta. Si el otro lado contesta y nunca termina, no tiene techo. El rsync del respaldo no lleva `BatchMode`, así que ni eso. Las dos unidades son `oneshot`, y systemd no le pone techo de arranque a una `oneshot` que no lo pide.
- La espera cuenta con el reloj de pared (`date +%s`). Si la laptop se suspende, o NTP corrige la hora en el medio, dura más o menos de lo que dice.
- Sólo del respaldo: tres destinos raros hacen que la sonda pregunte por otro camino que la copia. `RSYNC://` en mayúsculas, porque el guion distingue mayúsculas y rsync no; un `RSYNC_RSH`, un `-e` o un comando forzado en el servidor; y un destino que empieza con `-`, que ssh lee como una opción. En los tres la sonda falla, la espera se vence y rsync sale igual que hoy: suma hasta el techo, y no le quita la copia a nadie. Hoy no hay ninguno.

**Lo que falta, y no es código:**
- En la laptop, la unidad corre el guion del árbol donde se instaló (`/home/davantis/musubi`), y la unidad instalada no tiene la línea de la espera. El arreglo llega cuando ese árbol tenga el guion nuevo y se reinstale la unidad, con su permiso. Hasta entonces, el vigía la marca en rojo: «instalada difiere de deploy/systemd/».
- En el servidor, `/usr/local/bin/musubi-backup` es una copia instalada con sudo. Allá nadie pide la espera, así que la conducta no cambia, pero la huella sí: el vigía compara esa copia con el guion del repo (`GUIONES_DERIVADOS` en `verificar-despliegue.sh`) y va a dar rojo hasta que alguien la reinstale con sudo.

**2026-09-29 · A141 CERRADO — `internal/mcp` VIVÍA PEGADO AL TECHO DEL PRESUPUESTO PORQUE SUS PRUEBAS MIGRABAN 108 BASES DESDE CERO, Y EL ROJO LE TOCÓ A UN PEDIDO QUE LE SUMABA 1,4 S.**

El #720 (A139) dio rojo en la guarda del presupuesto: con `-race`, `internal/mcp` tardó 752,3 s, y con `RACE_TIMEOUT` en 25m y `MARGEN_MINIMO` en 2,00 el paquete más lento tiene que entrar en 750 s. El #720 le suma a ese paquete dos pruebas, que sin `-race` tardan 1,4 s. El rojo no fue ruido del runner: desde #713, las siete corridas de `main` dieron entre 729,1 y 745,2 s, un margen de 2,01× a 2,06×. Las siete anteriores, entre 655,7 y 681,8 s, salvo una de 518,9 s.

**Lo que se midió:**
- **Contención.** CI corre cuatro paquetes a la vez. Con #713, `internal/recalleval` pasó de 87 a 242 s, y en la misma corrida subieron `internal/mcp` (+63 s), `internal/memory` (+71 s) y `cmd/musubi` (+34 s). Sin `-race`, `internal/recalleval` tarda 4,4 s. De eso, 1,6 s son del corrector de tipeo de #713 en `TestTipeoNoRompeElDorado`, con 156 llamadas, y otros 1,6 s salen de 25 bases que las pruebas migraban desde cero.
- **Crecimiento propio.** Las pruebas de `internal/mcp` migraban 108 bases desde cero en cada corrida, y eso costaba 7 a 10 de sus 99 s sin `-race`. 48 de esas bases eran de la tabla del cooldown del 2026-09-26. Otras 54 salían de `memory.NewDbEngine(t.TempDir())` escrito tal cual: son 17 lugares en doce archivos de prueba, y varios son ayudantes que llaman muchas pruebas. Bajo `-race` la cuenta es otra: A45 midió quince pruebas de este mismo paquete, y pasaron de 69,8 s a 12,9 s con la plantilla.
- **Refutado:** que el corrector de tipeo encareciera a `internal/mcp`. Cien llamadas cuestan 0,12 s.

**Lo que se hizo.** Se aplicó el arreglo de A45 en los sitios que nacieron sin él. La prueba pide `memtest.DirSembrado(t)`, que trae la base ya migrada, en vez de un `t.TempDir()` que la primera apertura migra desde cero. Son 21 sitios de `internal/mcp` y 14 de `internal/recalleval`, y el cambio sólo toca archivos `_test.go`:
- `internal/mcp` migra 2 bases desde cero, y baja de 99 a 90 s sin `-race`:
  - la de la plantilla;
  - la de `TestI1ElEsquemaPublicadoEsElQueMigraLaBase`, que la migra a propósito porque es la prueba de ese camino.
- `internal/recalleval` migra 1, la de la plantilla, y baja de 4,4 a 2,8 s.
- Donde una prueba reabre el mismo directorio para simular que el cerebro se reinicia, la base se siembra donde nace el directorio y no adentro de `servidorSobre`. Sembrada adentro, la segunda vida pisaría la base de la primera y la prueba mediría un cerebro sin pasado: es la trampa que dejó anotada A45.
- Cada prueba termina igual que antes, contada por nombre:
  - `internal/mcp`: 1478 de primer nivel y 625 subpruebas;
  - `internal/recalleval`: 57 de primer nivel y 6 subpruebas.
  - El dorado del corrector da los mismos números.
- La base sembrada tiene el mismo esquema que la migrada, y eso lo exige `TestLaBaseSembradaEsIdenticaALaMigradaDeCero`, que compara el DDL. Los datos no los compara ninguna guarda: la revisión los volcó enteros y difieren en una sola fila de `meta`, la hora de `token_estimator_version`, que no lee nadie. Volcadas en segundos distintos difieren también en la hora de `schema_floor`, pero esa no sale de la siembra: la vuelve a grabar cada arranque, esté la base sembrada o no.

**Lo que no se hizo, a propósito:**
- No se subió `RACE_TIMEOUT` ni se bajó `MARGEN_MINIMO`.
- No se relanzó el trabajo hasta que saliera verde. `presupuesto-de-pruebas.env` ya lo dice: ese rojo «entrena a relanzar sin leer, y el día que el fallo sea real nadie lo mira».
- No se agregó una guarda contra la migración desde cero. Tendría que enumerar formas: agarraría la literal, pero no el `dir := t.TempDir()` que después se abre o se le pasa a un ayudante, y de esa forma salían 53 de las 108: 52 se sembraron, y la otra es la de `TestI1ElEsquemaPublicadoEsElQueMigraLaBase`, que migra a propósito. La guarda que mide el costo, venga de donde venga, ya existe: es la del presupuesto, y es la que lo encontró.

**Lo que queda, y se decide aparte:**
- `TestTipeoNoRompeElDorado` sigue corriendo el corrector 156 veces bajo `-race`. Es la próxima palanca si la contención vuelve. No se tocó porque su vara está calibrada sobre tres semillas.
- La otra está anotada en `presupuesto-de-pruebas.env`: tres de las pruebas más caras de `internal/mcp` leen este archivo entero, cada una por su cuenta.

**2026-09-29 · A138 CERRADO — EL MISMO COMMIT CONSTRUIDO CON OTRA ETIQUETA CONTABA COMO OTRO BINARIO, Y LA SERIE DEL BUILD NO SE APAGABA NI ACTUALIZANDO.**

`fleet.BuildDelAgenteDifiere` (A118) comparaba la versión entera como texto. Pero la versión que arma `construir.sh` lleva dos cosas que no salen del código:
- la etiqueta del track, que elige quien construye: `flota` el actualizador de Windows, `main` el redespliegue del cerebro;
- el largo de la huella, que `git rev-parse --short` alarga cuando el clon tiene más objetos.

Se vio el 2026-09-29, al preparar la actualización de gio: el cerebro corría `0.141.0-main.eb2cdb7` y el actualizador armó, del mismo commit, `0.141.0-flota.eb2cdb72`. Con la comparación textual, `musubi_fleet_device_agent_build_stale` habría quedado en 1 para siempre sobre una máquina al día, y `AgenteConBuildViejo` se habría disparado a la semana. Una alerta que no se apaga ni actualizando enseña a ignorarla.

**Lo que se hizo:**
- Se igualan el núcleo y el commit, y el commit por prefijo: la huella más corta tiene que ser el principio de la otra.
- Con tres límites, porque la serie no puede declarar «al día» a una máquina que no lo está:
  - la huella tiene al menos 7 caracteres hexadecimales en minúscula;
  - un build sucio no se iguala por commit: `eb2cdb72-sucio` ya no es una huella;
  - lo que no tiene esa forma (la familia de `git describe`, un `dev`) vuelve a la comparación textual.
- Sigue sin haber orden entre dos commits: la serie dice «otro código», no «más viejo».
- La ayuda de la serie deja de decir «BINARIO distinto (release Y commit)».

**Lo que encontró la revisión, y se arregló antes de unir:**
- El latido recortaba la versión a 64 bytes sin avisar, y `-sucio` va detrás de la huella. Un build sucio de etiqueta larga quedaba guardado como el build LIMPIO de ese commit, y la comparación por commit lo igualaba con el cerebro. La textual de antes no lo hacía: el hueco lo abría este cambio. Hoy no se alcanza, porque con las huellas de 7 u 8 caracteres de hoy pide una etiqueta de 47 o 48, y la ventana se ensancha con la huella. Pero la serie no puede declarar «al día» a una máquina que no lo está.
  - Ahora el recorte vive en el dominio, `fleet.VersionReportada`, y se marca con `…`, que no es hexadecimal: detrás del último punto ya no queda una huella.
  - `TestUnaVersionSuciaQueNoEntraNoSeGuardaComoUnBuildLimpio` lo mide de punta a punta: el latido, la fila y la serie.
  - El lado seguro tiene un costo: un build LIMPIO que no entra también pierde su huella y da «otro código» contra su mismo commit. Hoy no pasa, porque una versión mide unos veinte bytes. Se acepta porque ese error se ve, y el contrario esconde una máquina vieja.
  - `TestElAutorreporteSeRecorta`, que ya existía, mira el techo de lo que se GUARDA. Suma el sabotaje de comparar la versión recortada y guardar la cruda, que la prueba de punta a punta de A138 no ve.
- Ninguna prueba ejercitaba una huella en mayúsculas, y aceptarlas quedaba en verde. `TestSoloUnaHuellaDeGitSeIgualaPorPrefijo` suma el caso con las DOS cadenas en mayúsculas: con una sola, el prefijo ya no coincide y la fila no distingue nada.
- La huella no tiene techo de 40 caracteres, aunque el diseño lo decía: un repositorio con `sha256` las tiene de 64, y cortarlas dejaría afuera un commit legítimo. El registro y el código dicen lo mismo: «al menos 7». La ayuda de la serie no habla del largo.
- La segunda revisión encontró que la prueba del recorte no veía la marca. Armaba el caso contra el techo de 64, pero la función corta en 61 para dejarle lugar a la `…`, y ahí a una huella de 8 le quedan 5 caracteres, que ya no nombran un commit: recortar donde corta hoy, pero sin la marca, quedaba en verde. `TestUnaVersionRecortadaNoPasaPorUnBuildLimpio` suma el caso de la huella entera, la de `core.abbrev=40`, que a cualquiera de los dos cortes le quedan más de siete caracteres: es el caso en que la marca decide.
- También quedaban en verde otros dos cambios al recorte:
  - Partir un carácter en dos: el recorte retrocede hasta el principio del carácter, y sin eso la fila guardaba UTF-8 roto. No fabrica ningún «al día», el daño es de lectura. Lo mide `TestUnRecorteNoParteUnCaracterEnDos`.
  - Sacar los espacios después de mirar el largo, que recorta y marca una versión que entra. El bucle de «lo que entra no se toca» suma dos casos que pasan el techo sólo por los espacios.

**Las pruebas:**
- `internal/fleet/version_test.go` suma 13 sabotajes. Los 16 del archivo dan ROJO en el arnés, con motivos distintos.
- `deploy/pruebas/version-parseable.sh` gana los pasos 2b y 6. Arma con el `construir.sh` de verdad el mismo commit con otra etiqueta y una huella un carácter más larga, forzada con `core.abbrev`, y se lo pasa al comparador. El build sucio del mismo commit es el control: tiene que seguir dando «difiere».
- `TestLaVersionQueEmiteConstruirEsSiempreParseable` suma un sabotaje sobre la misma línea de `construir.sh` que el que ya tenía: separar la etiqueta de la huella con `-`. El de antes rompe el núcleo y cae en el paso 4; éste deja el núcleo sano y cae en el 6. Cada uno declara al otro en `colision_ok`, y el rojo lleva en su primera línea la primera queja del arnés, para que los dos no tengan el mismo motivo. La otra dirección, la misma línea escrita con llaves, queda en verde.

**Lo que no cambia:** `AgenteConBuildViejo` dice «un binario distinto del cerebro, dentro del mismo release», y su nota, «lo que cambió es el commit». Las dos siguen siendo ciertas, y cambiarlas dejaría una diferencia de despliegue en las reglas por una palabra.

**Lo que falta, y no es código:** redesplegar el cerebro con este cambio, con su permiso. Hasta entonces la serie sigue comparando texto.

**2026-09-29 · A137 CERRADO — EL CAMBIADOR LEÍA EL LANZADOR SIN LA BARRA, Y NINGUNA WINDOWS SE PODÍA ACTUALIZAR.**

Desde #575 (`9baf1dde`, 2026-09-20), el paso [4] de `deploy/cambiar-agente.cmd` leía `"%DIR%agente.cmd"`. `DIR` no trae la barra final: se la saca el recorte que sigue al `set DIR=%~dp0`. La ruta quedaba `…\AppData\Local\Musubiagente.cmd`, un archivo que no existe:
- `findstr` no encontraba nada y `MUSUBI_BRAIN_URL` quedaba vacía;
- el cambiador volvía atrás SIEMPRE, con un binario nuevo que estaba sano.

Lo midió gio el 2026-09-29, en el primer intento de actualizarla. Su `cambio.log` dice `FALLO: no pude leer MUSUBI_BRAIN_URL de "C:\Users\meirn\AppData\Local\Musubiagente.cmd"` y después `ROLLBACK HECHO`. La máquina quedó sana, con su binario de antes.

**Por qué no lo vio nadie:**
- Las guardas del cambiador miran que el entorno se DERIVE del lanzador (A129), no que la ruta al lanzador exista.
- El mensaje de `TestLaDireccionDelCerebroNoSeEscribeAManoEnLosGuionesDeWindows` recomendaba, como arreglo, esa misma línea sin la barra.
- Y el camino no corrió hasta gio. Los dos agentes de Windows de la flota tienen binarios anteriores a #575: `davantis-1` corre `1b3d170` (19/09) y gio `bfa4ac4` (11/09).

**Lo que se hizo:**
- La barra, en las dos líneas: la del `findstr` y la del mensaje de FALLO.
- El mensaje de la prueba de A129 recomienda ahora la forma con barra.
- La guarda nueva es `TestElCambiadorNoPegaUnNombreALaCarpetaSinBarra`:
  - deriva las carpetas recortadas de la línea `if %X:~-1%==\ set X=%X:~0,-1%`, sin una lista escrita a mano;
  - acusa un nombre pegado a una de ellas sin barra, en el código y no en los `REM`: `%X%nombre`, `!X!nombre`, o `%X%%NOMBRE%` si el nombre sale de otra variable. «Nombre» es lo que empieza con una letra, un dígito, `.`, `_`, `-`, o un `%` o `!` que abre otra variable;
  - si no encuentra la línea de recorte, falla, porque no midió nada.

Sus dos sabotajes, sacarle la barra al `findstr` y pegarle a la carpeta un nombre que sale de otra variable, dieron ROJO en el arnés por su propia aserción. Y la otra dirección de cada uno también la corre el arnés, y queda en verde: el recorte escrito con otra caja (`%dir%`, `Dir`), que para cmd.exe es el mismo, y el nombre en una variable con la barra afuera (`"%DIR%\%LANZADOR%"`). Los demás casos, probados a mano:
- la forma rota adentro de un `REM`: verde;
- sin la línea de recorte: rojo, por «no medí»;
- en minúsculas o con `!DIR!`: rojo;
- `%DIR:~-1%` y `"%DIR%\x"`: verde.

**Lo que la guarda no distingue, medido en la revisión y sin ningún caso en el guion de hoy.** Da rojo, en voz alta, sobre tres formas correctas: `%%DIR%%\agente.cmd` (la doble expansión de `call set`), `%DIR%!` cuando el `!` es un signo, y `"%DIR%%LAN%"` si `LAN` ya empieza con la barra. Y deja pasar un nombre que empiece con `~`, `$`, `[` o `^`. Si alguna de esas formas hace falta, se le enseña a la prueba.

**Lo que falta, y no es código:** reintentar gio y, cuando vuelva a estar en línea, `davantis-1`, cada una con su permiso.

**Ojo con qué copia del actualizador se invoca.** `deploy/actualizar-agente-windows.sh` compila el binario en un árbol limpio del commit que se le pasa, pero el cambiador lo copia de `$REPO` (`cp "$REPO/deploy/cambiar-agente.cmd"`), y `$REPO` sale de `MUSUBI_REPO` o de la carpeta donde vive el guion, no del directorio actual. Invocar el guion de un árbol anterior a este arreglo le sirve a la máquina el cambiador roto, aunque el commit pedido ya lo tenga arreglado y aunque se lo llame parado en un árbol arreglado.

**2026-09-27 · A133 CERRADO — EL AGENTE MANDA SU HORA, Y EL CEREBRO PUBLICA CUÁNTO ESTÁ CORRIDO CADA RELOJ, CON SU SIGNO.**

La fila proponía medirlo en el cerebro con lo que ya llegaba: `tomada` cruda − llegada, antes de recortarla. **Decisión del usuario:** que el agente mande su hora; descartó la variante «sólo en el cerebro». `tomada` no es la hora en que el latido salió, y restarla fallaba de dos formas:
- **Inventaba atraso.** La muestra se toma ANTES de lo lento del latido: la enumeración de servicios (~3 s de WMI en Windows cada vez que vence su caché) y la sonda de alcance. Restarla habría publicado segundos de atraso que no existen, justo en las máquinas Windows.
- **Dejaba máquinas sin medir.** Un latido sin muestra no trae `tomada`: una máquina sin la capacidad `metrics`, o una muestra que el cerebro descarta, se quedaba sin reloj.

**Lo que se hizo** (capver 4):
- El latido lleva `enviado_ms`, sellado con el reloj del agente justo antes de mandarlo. Viaja como entero y no como fecha: un `time.Time` fuera de los años 0 a 9999 hace fallar el `json.Marshal` del latido entero, y el agente lo mandaría sin cuerpo, así que la máquina con el reloj más roto sería justo la que no se ve.
- El cerebro toma la hora de llegada ANTES de tocar la base y guarda `enviado − llegada` por máquina, en memoria, vigente 90 s. Un latido sin hora borra la medición; uno rechazado no la toca.
- Se publica como `musubi_fleet_clock_offset_seconds` (sólo por el scrape; positivo = adelantado) y como `reloj_desfase_s` en `musubi_fleet_list`. La alerta es `RelojDesfasado` (más de 30 s durante 15 min), con su runbook. Sin medición no hay serie ni campo: nunca un 0.

**El umbral de 30 s no está medido: es un default**, puesto donde empiezan a fallar los códigos TOTP. La exposición que citaba la fila —hasta 2 s adelante en 30 días— queda 15 veces por debajo. **El usuario lo confirmó el mismo día, junto con el plazo de 15 min**, frente a 10 s y a 60 s.

**Las guardas, con sus sabotajes corridos por el arnés.** Todas dieron ROJO por su propia aserción:
- En el agente: sellar con la hora de la muestra; descartar un reloj que no cabe en una fecha.
- En el cerebro:
  - restar al revés, o devolver la magnitud en vez del desfase;
  - restar en milisegundos, que desborda con un reloj absurdo;
  - no borrar ante un latido sin hora; sacar la vigencia, o hacerla durar más que la máquina en línea;
  - tomar la llegada después de la base, sea de la transacción del latido o de resolver el token, o anotar un latido rechazado;
  - medir sólo si la muestra se guardó;
  - emitir 0 sin medición, no pasarle la medición al `/metrics` real, o sacar el campo del listado.
- En la custodia del descarte del scrape: sacar la serie de `seriesSoloDelScrape`. La ve porque la prueba le da al render una medición real del reloj.
- En la alerta: compararla con signo, que calla a un reloj atrasado; escribir mal el nombre de la serie; invertir la guarda de la máquina caída o la de mantenimiento; sacarle el plazo. La prueba evalúa la `expr` real con desfases de ejemplo (±45 s dispara; ±20 s, máquina caída o en mantenimiento, no), y fija el `for: 15m`. Para eso el evaluador de escenarios aprendió `abs` y `unless`.

**La revisión adversaria encontró dos huecos, y los dos eran de custodia, no de conducta:**
- **Ninguna prueba leía la `expr` de `RelojDesfasado`.** Sin el `abs`, con el umbral en 3000, con el plazo en 15 h o con la serie mal escrita, las 99 pruebas que leen reglas seguían verdes. Lo único que la vigilaba era la guarda genérica de mantenimiento; la de la máquina caída sólo mira las series `musubi_fleet_(device|service)_*`, y el desfase no es una de ellas. De ahí salió la prueba de escenario de arriba.
- **La guarda de la llegada miraba una sola espera de la base.** La demora sólo estaba en la transacción del latido, y antes de ella el handler ya resolvió el token. Una llegada tomada entre las dos pasaba en verde. Ahora la base lenta demora también `DevicePorTokenConRotacion`, y ese sabotaje tiene su directiva.

Y uno que la revisión descartó, y no era descartable: la prueba de la vigencia medía contra su propia constante, así que multiplicarla por diez daba VERDE. Ahora la deriva de `umbralEnLineaPara`, que es lo que la vigencia tiene que igualar.

**Visto de paso, y arreglado en el mismo PR.** Esa custodia renderizaba sin vida de red (`vidaDe` nil), así que su mitad (2) no veía `musubi_fleet_net_up`:
- Sacar esa serie de `seriesSoloDelScrape` pasaba en verde. Medido contra la prueba de antes del arreglo.
- Y con la serie ya fuera de la lista, un renombre posterior al prefijo descartado no lo habría cazado ninguna de las dos mitades.

Ahora la prueba siembra una medición por el camino real (`medirVidaDeRed` con el tailnet sustituido), y su tercer sabotaje da ROJO. Tiene además un piso: falla si el reloj o la vida de red sembrados dejan de llegar al render, que es justo como la mitad (2) quedaría ciega otra vez sin que nadie lo note.

**Lo que falta, y no es código: desplegar**, en este orden:
1. El cerebro, con `sudo`: lo hace el usuario.
2. Las reglas de Prometheus, los DOS archivos juntos: `musubi-alerts.yml` custodia que el de flota tenga 42 reglas.
3. Cada agente.

Un agente capver 4 contra el cerebro viejo sigue latiendo: recibe la nota «capver 4 fuera de la banda del cerebro (1..3)» y no se lo mide.

**2026-09-27 · A121 CERRADO — LO HABÍA CERRADO #535 EL 2026-09-16, Y LA FILA SE QUEDÓ ONCE DÍAS EN LA TABLA 1.**

No hubo trabajo nuevo. #535 («Cierra A121») hizo las dos cosas que quedaban, pero escribió el cierre adentro de la fila en vez de mudarla a esta sección. El encabezado contaba 25 abiertos cuando quedaban 24.

**Por qué no la vio ninguna guarda.** Las tres que existen para esto miran donde se decide, y ahí la fila decía «abierto»:
- `TestNingunaFilaDeLaTabla1SeDeclaraCerrada` lee la columna «Slice», y decía «sin asignar», que es una asignación viva.
- `TestNingunTituloDeLaTabla1EmpiezaDeclarandoCierre` lee la cabeza del título, y el título arranca con «La sonda», no con un veredicto.
- `TestNingunCaboVivoTieneEntradaDeCierre` no tenía qué cruzar: la entrada de cierre no existía.

El cierre estaba escrito en «Por qué no está» («SE CERRÓ ACÁ»), y esa columna no la lee ninguna guarda, a propósito: ahí va la prosa, y leerla es lo que hizo acusar a A31 por «falla cerrado». No se suma una guarda que busque esas palabras, porque sería enumerar formas: la próxima fila diría «quedó resuelto».

**Medido hoy, antes de mudarla:**
- Las tres guardas que nombra la fila existen y pasan: `TestLaSondaNoSeAutorizaSolaPorTenerCredenciales`, `TestElCorredorDeSabotajesNoLeHeredaLasCredencialesAGoTest` y `TestCadaExencionPorTagSeCompilaEnAlgunPasoDelCI`.
- El paso `go vet -tags sonda ./internal/mcp/` está en `.github/workflows/ci.yml` y compila.

**Visto de paso, y arreglado en el mismo PR.** Al devolver la fila a la tabla 1 para ver caer a `TestNingunCaboVivoTieneEntradaDeCierre`, la guarda dijo «línea 27 de ABIERTO.md», y la fila estaba en la 735: contaba desde «## 1 ·». Ahora las dos partes del registro conservan la numeración del archivo, y lo cuida `TestLasPartesDelRegistroConservanLaNumeracionDelArchivo`, con tres sabotajes.

El texto de la fila, entero, como lo dejó #535:

**La sonda ya no se autoriza sola ni puede pudrirse en silencio; y el allowlist dejó de afirmar cobertura de CI sin medirla** — **2026-09-16 · EL CABO ESTABA DESACTUALIZADO EN SU MITAD GRAVE, Y ESA MITAD YA ESTABA CERRADA.** El daño (2) —«un tag que convierte una corrida local en tráfico a producción»— lo resolvió `laSondaTienePermiso()` (`internal/mcp/sonda_permiso_test.go`): exige `MUSUBI_SONDA_CONTRA_PRODUCCION` explícito, así que tener credenciales en el entorno ya NO autoriza. Está custodiado por dos guardas que corren en `go test ./...` sin ningún tag: `TestLaSondaNoSeAutorizaSolaPorTenerCredenciales` prueba LAS DOS DIRECCIONES (sin permiso no corre; con permiso sí — sin la segunda, la guarda la satisfaría una sonda que nunca se puede encender) y `TestElCorredorDeSabotajesNoLeHeredaLasCredencialesAGoTest` verifica que `sabotaje.sh` limpie el entorno en SUS DOS invocaciones. Y las «5 funciones invisibles» tampoco eran un agujero: `TestNingunaPruebaQuedaFueraDeLaCompilacionSinDecirlo` las enumera en un allowlist que EXIGE motivo, detecta la exclusión por sufijo de plataforma y por `//go:build`, controla haber mirado ≥100 archivos y denuncia exenciones rancias. **LO QUE SÍ QUEDABA, Y SE CERRÓ ACÁ.** (a) El daño (1) era real: la sonda no se compilaba en NINGÚN paso del CI —el único `-tags` del workflow era `treesitter`—, así que podía pudrirse sin que nada se pusiera rojo. Su motivo en el allowlist justificaba no EJECUTARLA (sale a la red), y de ahí se seguía sin decirlo que tampoco se compilaba: **compilar no sale a la red**. Se agregó `go vet -tags sonda ./internal/mcp/` al job principal, que compila sin abrir un socket. (b) El hallazgo lateral, que era peor: el allowlist justificaba tres entradas diciendo «tag `treesitter`, encendido explícitamente en el job de polyglot del CI» — **una afirmación sobre otro archivo, en prosa, que nadie verificaba**. Si ese job cambiaba sus tags, el allowlist seguía diciendo que estaban cubiertas y las tres se volvían invisibles de verdad, en silencio: el mismo defecto que esa guarda existe para impedir, alojado en su propia justificación. Lo cierra `TestCadaExencionPorTagSeCompilaEnAlgunPasoDelCI`, que DERIVA los tags encendidos del propio workflow —incluyendo seguir `-tags "$TAGS"` hasta su asignación— y exige que toda exención por tag se compile en algún paso. **MEDIDO EN LAS DOS DIRECCIONES**: sacar el paso de la sonda la pone roja nombrando `sonda_diseno_test.go`; sacarle `treesitter` al `TAGS` acusa a las tres de polyglot; sobre el árbol sano, verde. **Y LA PRIMERA VERSIÓN DE ESA GUARDA ACUSÓ A LAS TRES SANAS**, porque su regex no seguía la variable — lo delató el control de «¿midió algo?» que la propia guarda lleva («se derivaron 1 tags y el workflow usa varios»), antes de que la acusación se tomara en serio.

**2026-09-27 · A136 CERRADO — LAS SHELLS VENCIDAS SE CIERRAN EN SU PROPIO RELOJ, AUNQUE EL BARRIDO DE LA FLOTA ESTÉ APAGADO.**

`cerrarShellsVencidas` sólo corría adentro de `barrerFlotaUnaVez`, y con `fleet.probe_minutes` negativo el barrido no corre nunca. Medido al cerrarlo, y peor de lo que decía la fila:
- **El 410 no mata el canal.** `autorizarShell` rechaza cada pedido sobre una sesión vencida, pero `handlerShellOut` y `handlerShellIn` sólo contestan: no la cierran.
- **En una Tier B el canal es el `ssh` que sostiene el cerebro.** El proceso remoto quedaba vivo AUNQUE el operador siguiera pidiendo.
- **La bitácora mentía.** La fila quedaba «activa», y las que dejaba abiertas un reinicio (`CerrarSesionesShellVencidas`) no se cerraban nunca.

**Exposición: 0**, porque producción usa el default de 5 min.

Ahora las cierra `RunTechosDeShell`, un vigía propio:
- **Cuándo corre.** Hace una pasada al arrancar y otra por minuto, sin preguntar por el intervalo de sondeo, por `flotaBusy` ni por la lista de proyectos.
- **Un dueño solo.** El barrido dejó de cerrar shells.
- **El servidor lo espera.** `ListenAndServeHTTP` lo lanza y lo ESPERA al volver, por sus dos salidas y con cualquier pasada en curso, la del arranque o la de un tick: el vigía escribe en la base, y las pruebas la cierran enseguida, igual que `musubi serve` cuando se apaga.

Los docs de `ProbeMinutes` y de `config.example.yaml` dicen ahora qué apaga de verdad un negativo: el barrido entero, con las políticas, la poda y las rotaciones vencidas. Las shells no.

**Guardas.**
- **`TestLosTechosDeShellSeAplicanAunqueElSondeoNoCorra`**, reescrita con el mismo nombre, corre el vigía real en cuatro mundos: normal, barrido apagado, barrido en vuelo y lista ilegible. Siembra dos sesiones, una detrás de la otra y las dos después de la pasada inicial, así que a cada una la cierra otro tick. Tiene seis sabotajes: tres acoplamientos, uno por mundo, y tres formas de dejar de vigilar (el tick sin pasada, un `for` de una vuelta y un `Timer` en vez de un `Ticker`).
- **`TestElServidorAplicaLosTechosDeShellConOSinBarrido`** arranca el servidor de verdad, con el barrido apagado y con el barrido encendido.
- **`TestElServidorEsperaAlVigiaDeShellsAlApagarse`** frena una pasada y exige que el servidor no vuelva hasta soltarla, y que después vuelva. Mide las dos salidas, cuando lo apagan y cuando se cae solo, con la pasada al arrancar frenada. Cuando lo apagan, frena además la de un tick: frenando sólo la primera, una pasada de tick lanzada en su propia goroutine pasaba en verde (lo midió la segunda vuelta de la revisión).
- **`TestLaPasadaAlArrancarCierraLasFilasDeUnReinicio`**: la pasada al arrancar cierra una fila vencida sin canal, que es lo que deja un reinicio.
- **`TestElBarridoDeFlotaNoCierraShells`**: un barrido de verdad, sobre una máquina con una política que actúa, deja como estaba una sesión vencida. Con dos dueños, en el default un vigía roto no se notaría. La máquina es lo que hace que el barrido recorra el bucle de proyectos: sin ella, un cierre metido adentro del bucle pasaba en verde (lo midió la segunda vuelta de la revisión).
- **`TestElVigiaDeShellsPasaMuchoMasSeguidoQueElTechoMasCorto`**: la cadencia de producción no pasa de un décimo del techo más corto, porque lo que tarda el vigía se le suma a cada techo.
- **`TestElVigiaPasaAlRitmoDeSuCadencia`**: el reloj del vigía es esa cadencia. La prueba de arriba acota la variable, y con un `Ticker` armado con la cadencia por 60 la suite entera pasaba (lo midió la segunda vuelta de la revisión).
- **`TestElVigiaCierraLaSesionCuandoVenceYNoAntes`**: una sesión VIVA que vence mientras el vigía corre se cierra cuando vence, y no antes. Las demás nacen vencidas hace horas, así que ninguna distinguía el reloj: un vigía con la hora atrasada una hora pasaba toda la suite (lo midió la revisión adversaria).

**Queda afuera, dicho:**
- **El 410 sigue sin matar el canal** (el «cierre al paso»). El vigía lo cierra a lo sumo un minuto después; sumarlo sería defensa en profundidad.
- **Lo demás del barrido sigue colgando del sondeo:** la poda de salidas y de cooldowns, el abandono de las rotaciones vencidas y la vida de red. El doc de `ProbeMinutes` lo dice.

**2026-09-26 · A132 CERRADO — EL INVENTARIO YA NO DICE QUE UNA POLÍTICA ACTUARÍA CUANDO EL BARRIDO NO LA VA A VISITAR.**

`musubi_fleet_list` publicaba `puede_actuar: true` sin `inerte_por` en dos casos en que ninguna política corre:
- **Con el barrido apagado.** Con `fleet.probe_minutes` negativo, `RunFlotaScheduler` vuelve al instante.
- **Con el tenant de la máquina fuera del tope.** El tope es `proyectosParaVigilar`: 64 por barrido, en orden de `project_id`.

A131 lo había dejado como frontera escrita, para converger. **Exposición en producción: 0**, porque hay un solo tenant con máquinas y el sondeo está en su default.

Ahora son dos frenos del conjunto cerrado, `barrido_apagado` y `fuera_del_barrido`. Van PRIMERO en `porQueNoActuaria`, antes que la ventana y la autoridad: son del cerebro entero, y mientras frenan ninguna otra compuerta llega a preguntarse. **El inventario no tiene una copia de la regla:**
- **«Apagado» es `barridoApagado()`**, lo mismo que mira `RunFlotaScheduler` para no arrancar. El intervalo dejó de ser un parámetro del scheduler: lo lee de `s.sondaIntervalo`, el mismo campo que lee el inventario. Así es irrepresentable arrancarlo con un número distinto del que mira el panel.
- **«Fuera del tope» sale de `proyectosDelBarrido()`**, la lista pura que recorre el barrido. `proyectosAVigilar` quedó como el envoltorio que avisa. El inventario no pasa por él, así que no dispara `barrido_truncado:*`.
- **Si la lista no se puede leer, la tool devuelve error** en vez de un veredicto: con esa falla, el barrido tampoco corre sobre nadie.

**Guardas.**
- **La tabla** de `TestLaPoliticaActuaDondeSuPrincipalPodriaYElInventarioLoDice` ganó cinco filas que comparan el inventario contra el scheduler y el barrido REALES:
  - el barrido apagado: el scheduler real tiene que VOLVER SOLO;
  - el barrido encendido: el scheduler real, con un sondeo de 100 ms, tiene que actuar y SEGUIR barriendo;
  - la máquina en el tenant 65, afuera del tope;
  - la máquina en el tenant 64 de 64, justo adentro;
  - la máquina en el tenant 64 de 65, adentro con el tope recortando a otro.
- **`politicas_barrido_global_test.go`** suma siete pruebas:
  - la lista ilegible;
  - el orden frente a la ventana;
  - que sin políticas el inventario no pregunte por el barrido;
  - que el inventario no dispare el aviso del recorte;
  - que un tenant que vuelve a entrar al tope se vea y actúe en el mismo servidor;
  - el valor cero de `barridoDePoliticas`;
  - `TestElServidorArrancaElBarridoQueElInventarioDaPorCorriendo`, que custodia la línea de `ListenAndServeHTTP` que lanza el scheduler, y que no tenía guarda.
- **La tabla de episodios** exceptúa los frenos globales, derivados del AST de `frenoSobre`. Su tick es `aplicarPoliticas`, que corre después de esas compuertas.
- **El panel** tiene texto para los dos frenos nuevos.

**La revisión adversaria pidió cambios, y los midió.** Había seis mutaciones de producción que dejaban `internal/mcp` y `cmd/musubi` enteros en verde:
- **Un scheduler que, apagado, sigue corriendo con el intervalo por default.** Agotaba la espera sin encolar nada.
- **Un Timer en lugar del Ticker.** Actúa una vez y no vuelve a barrer.
- **Las dos caras de la celda «el tope recorta y la máquina queda adentro».** Ninguna fila la armaba.
- **Una lista memorizada por servidor.** Sólo se ve cuando un tenant vuelve a entrar.
- **Borrar `go s.RunFlotaScheduler(ctx)`.**

Hoy las seis dan ROJO por su guarda. Cada una tiene su directiva, salvo la cara del inventario de la celda con recorte, que comparte el `de` con otra y se midió a mano. Queda dicho lo que la prueba del scheduler no puede ver: uno que vuelva solo pero deje otra goroutine barriendo con su propio reloj. Cerrarlo pediría un ticker inyectable.

La misma revisión encontró **A136**: `probe_minutes` negativo apaga el barrido ENTERO, y con él el cierre proactivo de las shells vencidas, mientras el doc dice que apaga sólo el sondeo. Abre en la tabla 1.

**2026-09-26 · A134 CERRADO — LA PRUEBA DEL LEDGER MEDÍA LA DISPONIBILIDAD Y DECÍA QUE MEDÍA LA ATOMICIDAD; AHORA MIDE LO SEGUNDO Y NO DEPENDE DE LA CARGA.**

`TestLedgerDosTerminalesALaVezNoSePisan` falló una vez en Windows con `SQLITE_BUSY` y pasó al relanzar. **Producción estaba bien configurada**: el DSN de todo motor que escribe lleva `_txlock=immediate` y `busy_timeout(5000)`, y `database.go` explica por qué hacen falta los dos. El `SQLITE_BUSY` al abrir la transacción quería decir que una conexión **esperó los 5 s completos** sin conseguir el lock. La prueba eran cuatro goroutines del MISMO motor sumando cuarenta veces cada una en un bucle cerrado, y con el runner cargado (el paquete tardó 648 s) una se quedó sin turno. Era inanición bajo carga. La prueba la contaba como «una escritura concurrente se comió sumas», y eso nunca pasó.

**Y NO TENÍA SABOTAJE**: nadie la había visto roja sin la transacción. Se reescribió en su lugar, con el mismo nombre:
- Hay dos MOTORES sobre la misma base, que son dos terminales de verdad, cada una con su pool.
- Un punto de enganche en `LedgerAdd` (`ledgerEntreLeerYEscribir`, que en producción no hace nada) frena a la terminal A entre la lectura y la escritura, con la transacción abierta.
- Mientras A está frenada, B **no puede** terminar de sumar. Al soltar A, B lee lo que A escribió.

El orden se fuerza, así que nada depende de la velocidad de la máquina: 30 corridas seguidas pasan, unos 0,34 s cada una.

**Da rojo por los dos caminos que rompen el invariante, cada uno con su motivo.**
- Leer el ledger ANTES de abrir la transacción, que es la directiva: «terminal-a=0 (quería 7)… una terminal pisó la cuenta de la otra».
- Sacar `_txlock=immediate` del DSN, medido a mano: «la terminal B terminó de sumar mientras A estaba frenada… la suma no toma el lock de escritura al nacer».

**Lo que no cambia, y conviene tenerlo presente:** los llamadores del hook descartan el error (`_, _ = store.LedgerAdd(...)`). Si alguna vez dos procesos reales compiten más de 5 s por el lock, se pierde un incremento de telemetría, en silencio. Con la concurrencia de hoy, un hook y un daemon por terminal, no pasa. La espera entre procesos la sigue custodiando `TestSinArranqueElLedgerEsperaAlOtroEscritor`.

**2026-09-26 · A131 CERRADO — LAS GUARDAS QUE SE PODÍAN SATISFACER SIN ARREGLAR NADA QUEDARON CERRADAS, Y ABRIRLAS DESTAPÓ DOCE DEFECTOS VIVOS.**

El cabo preguntaba si una guarda se puede satisfacer **sin** arreglar el defecto que custodia: que el sabotaje declarado encienda no prueba que no haya otro camino. **Rondas 1 a 4** (retícula de consentimiento y capacidades, eje de aprobación, candado y credenciales; #622, #626, #628 y #629): 8 de 8 guardas auditadas tenían un segundo camino, y dos eran vivas. **Rondas 5 a 9** (#637, #638, #642 y #643): los estados de servicio, el `capver` ausente, las marcas del panel, y la contraseña de una sesión de pantalla que el agente imprimía en su resumen. **La auditoría grande**: 41 guardas, **76 hallazgos** en diez temas, cada uno verificado por un refutador independiente que ejecutó la mutación y una sonda. Los dos cuyos refutadores murieron (P2-m6 y P2-m7) los reprodujo el tema que los cerraba, y eran huecos reales.

**CÓMO SE IMPLEMENTÓ, porque el orden fue lo que lo hizo tratable.** Diez temas en dos carriles ENCADENADOS, cada tema sobre la punta final del anterior: políticas (T1 → T5 → T2 → T3 → T4 → T6) y cronología (T8 → T7 → T9 → T10). Sacarlos todos de la misma base dejaba cuatro ramas editando `politicas.go` por separado. Encadenados, dos ítems llegaron cerrados de rebote por el tema anterior (P4-m5 y P4-m8) y se marcaron así, con la línea que lo muestra. Cada tema pasó por implementación, revisión adversaria que reproduce CADA mutación original y exige ROJO por una guarda de comportamiento, corrección y re-revisión. Antes de cada PR, el orquestador volvió a correr, sobre el `main` del momento, la suite, los barredores de repo, el censo y las directivas de los archivos tocados. PRs: #658 (T8), #660 (T1), #661 (T5), #662 (T7), #676 (T9), #677 (T2), #681 (T3), #682 (T10), #687 (T4) y #688 (T6).

**LOS DEFECTOS VIVOS, uno por tema, más los de las rondas:**
- Pedir la cronología o el contexto de una máquina con la ventana máxima contestaba -32603, y un `horas` gigante o diminuto caía en silencio en la default de 24 h (T8).
- `puede_actuar` decía «actuaría» con la máquina en `pide`, en `prohibido` o en mantenimiento, y el panel explicaba toda política inerte con un texto fijo de dos causas (T1).
- El aviso que una política le encola al usuario de una máquina se firmaba como pedido por una persona (T5).
- Con una credencial de sólo `exec`, un argv como `["", "musubi:pantalla", …]` se encolaba, se guardaba limpio y el agente abría una sesión de pantalla: la puerta lateral de S6, abierta por la forma (T7).
- Una duración sin comienzo medía 292 años, la vista y la toma de un pendiente vencían con relojes distintos, y `musubi_fleet_shell_log` daba duraciones negativas (T9).
- Una muestra fechada en el futuro contaba como fresca hasta un umbral más. **Decisión del usuario:** recortarla a la hora de llegada, para que la frescura la mida el reloj del cerebro. La consecuencia, aceptada, abre A133 (T2).
- Una ventana de mantenimiento sumaba `mantenimiento` a políticas que ni nombran la máquina, y un `service:` con bordes validaba y no actuaba nunca (T3).
- Una shell viva se dibujaba `perdido`: la cota de A60 suponía que todo lo que atiende el agente está acotado por el timeout de un comando. Ahora es la peor tanda real, 3 h 32 min 43 s (T10).
- Un `name:` con bordes perdía el cooldown en cada reinicio y en cada poda (T4).
- La guarda de la siembra del contador miraba 4 de los 7 resultados: ahí lo vivo era la guarda y no producción (T6).

**LO QUE LAS REVISIONES ENCONTRARON UNA Y OTRA VEZ, y es lo reusable.** (1) **La guarda que castiga el arreglo.** Una guarda «estructural» que comparaba el TEXTO de cuatro funciones de producción era un golden: ponía en rojo cuatro reescrituras equivalentes. `TestLaClasificacionPorNombreSoloComparaElNombreEntero` ahora afirma el invariante de uso sobre el AST resuelto con `go/types`. Otra exigía llamadas DIRECTAS y castigaba un helper; `TestElRelojDeLaColaSeCuentaEnUnSoloLugar` ahora sigue el grafo de llamadas. Toda reescritura equivalente quedó declarada con `arreglo_de`/`arreglo_a`, así que el arnés mide las dos direcciones en cada corrida. (2) **La lista escrita a mano de un conjunto cerrado**, que es el defecto que A131 vino a cerrar, apareció en tablas NUEVAS de tres temas y se derivó de su fuente cada vez. (3) **La mención en lugar del efecto.** La guarda del panel buscaba `INERTE_POR[…]` en el texto y una lectura muerta la contentaba. `TestElPanelDibujaPorQueCadaPoliticaEstaInerte` ejecuta el JavaScript real con node y exige lo DIBUJADO.

**LO QUE COSTÓ EL INSTRUMENTO, para el que siga.**
- El índice de una directiva dentro de su paquete se saca anclado al DIRECTORIO EXACTO. Sin ancla, la prosa de otra directiva que nombra la ruta, o un subpaquete como `internal/fleet/fleettest`, corre la numeración, y `-correr -desde N` mide otra cosa.
- «Sin veredicto» no es verde. Así apareció la directiva de `TestNoHayShellImplicito`: su sabotaje usaba `strings.Join` en un archivo que no importa `strings`, no compilaba en ningún lado, y la guarda estaba sin medir desde antes de A131. Se arregla en este mismo cierre. La otra directiva que la revisión de T1 encontró hueca, la de `TestLasPoliticasNoActuanSobreUnaMaquinaEnMantenimiento`, ya la había arreglado #652. La revisión la midió sobre una rama con base anterior, y lo que era cierto en la rama no lo era en `main`.
- Una rama que sólo agrega pruebas puede cruzar `UMBRAL_GUARDA_LINEAS_TEST`. Eso le pasó a `internal/fleet` con T9 y lo cazó `internal/testbudget`, que es un barredor de repo.
- La caché de compilación es de toda la máquina, y vaciarla mientras otro compila da «could not import» en la rama ajena.
- Tres cortes de red y tres reinicios de sesión mataron agentes a mitad de camino. Dos dejaron trabajo sin commitear en el índice, y uno dejó la mutación P3-m3 aplicada en disco. Se rescató cada diff antes de tocar el worktree, y se distinguió el sabotaje del arreglo comparando el disco contra `HEAD` con la mutación aplicada.

**LO QUE QUEDA, con número:**
- A132: el indicador no ve el barrido apagado ni el tope de proyectos.
- A133: el desfase del reloj de los agentes.
- A134: el ledger inestable en Windows.
- A135: seis bordes chicos medidos y sin guarda.

**2026-09-22 · A130 CERRADO — EL FUNNEL SIGUE ARRIBA, Y LO QUE SE CERRÓ FUERON DOS RUTAS.**

Aplicado y verificado **del lado público**, que era el punto: por `https://<nodo>:8443` —el Funnel, no el loopback— `/metrics` pasó de **200 a 404** y `/debug/pprof/` a 404, mientras `/web/` sigue en **200** y `/config` en 200. El certificado sigue validando (`ssl_verify_result=0`), así que el TLS del Funnel quedó intacto.

**LO QUE ESTE CABO CAMBIÓ DE OPINIÓN AL MEDIRLO.** Entró al registro como «público, sin tocar», con tono de agujero pendiente. Medido entero, el Funnel está publicado **a propósito**: es por donde el frontend del ERP de Altura —que vive en Vercel, o sea en internet— alcanza a OpenObserve, y la unit se llama `caddy-rum.service` (RUM, *Real User Monitoring*). **Apagarlo rompía el ERP.** Lo que sobraba eran dos rutas de diagnóstico contestando sin credencial.

**Y EL ARREGLO OBVIO ERA EL QUE ROMPÍA.** La propuesta natural era cerrar las tres rutas abiertas: `/metrics`, `/config` y `/debug/pprof`. Antes de entregarla se midió el bundle del frontend (`/web/assets/index-*.js`, 4,7 MB): **`/config` aparece 13 veces y `/metrics` cero**. El frontend pide `/config` al arrancar, así que cerrarlo habría roto la UI que el Funnel existe para servir — el arreglo causando exactamente el daño que el «problema» no estaba causando. Lo que `/config` publica (la versión exacta) se acota **actualizando OpenObserve**, no tapando la ruta. **Regla:** antes de cerrar una ruta «que nadie usa», grepeá el bundle del cliente que la consume.

**SE ENTREGÓ COMO GUION Y NO COMO RECETA, Y ESO FUE LO QUE LO HIZO APLICABLE.** El Caddyfile vive en el home de `mon` (0700), así que **quien lo aplica no es quien lo escribió** — y una receta de cinco pasos ejecutada por otro es donde se pierde el paso 4. `deploy/cerrar-metrics-del-funnel.sh` respalda, **aborta sin tocar nada** si `reverse_proxy` no aparece exactamente una vez (no edita a ciegas un archivo que nadie de este lado pudo leer), es idempotente, valida con `caddy validate` antes de recargar, comprueba **las dos mitades** y **revierte solo** si `/web/` deja de dar 200.

**TRES INTENTOS FALLIDOS ANTES DE QUE CORRIERA, Y LOS TRES ERAN LA MISMA SUPOSICIÓN: que el entorno de quien escribe el comando es el de quien lo corre.** (1) `sudo -u mon` en la máquina de desarrollo → `unknown user mon`: ese usuario sólo existe en el servidor. (2) La ruta `deploy/…` relativa al repo → **`Permission denied`**, y el síntoma engaña: no hay checkout del repo en el servidor, y como `/home/musubi` es 0700 `mon` ni siquiera puede atravesarlo, así que el error no es `No such file`. El guion tiene que vivir en `/tmp` (1777). (3) `sudo` tiene `env_reset`, así que a `mon` no le llega `XDG_RUNTIME_DIR` y `systemctl --user` falla con «Failed to connect to user scope bus» — **después** de haber editado el archivo. Eso estaba escrito en el `CLAUDE.md` del repo desde el 2026-09-19: la regla vivía en la documentación y el guion no la heredaba. Ahora la lleva adentro, y si la recarga falla igual, revierte.

**LO QUE QUEDA Y NO ES DE ESTE CABO:** `/config` sigue publicando la versión exacta (`v0.91.1`) y el commit hash. Se acota subiendo OpenObserve.

**2026-09-22 · A123 CERRADO — EL CORPUS LLEGÓ AL 98,6 % EJECUTABLE, Y LO QUE QUEDA NO ES DEUDA SINO UNA PREGUNTA DISTINTA (A131).**

El cabo pedía que las promesas de sabotaje dejaran de ser prosa que nadie puede correr. Su última lectura, del 2026-09-19, daba **868 anclas · 247 mecanizadas · 617 en prosa · 28,5 %**. Hoy `go run ./deploy/cmd/arnes -validar` da **913 directivas · 0 rotas · 0 huérfanas · 0 colisiones sin contestar · 1 en prosa · 98,6 %**.

**LA ÚNICA QUE QUEDA EN PROSA NO ES OLVIDO Y POR ESO NO REABRE EL CABO.** `TestContraUnPrometheusDeVerdadAceptaElSobreYQuedaConsultable` se saltea sin `MUSUBI_OTLP_REAL`. El arnés tiene `env=` para declararla, pero nadie la habría visto en ROJO — y una directiva sin verificar es exactamente la clase de cobertura que este arnés existe para no contar.

**EL INSTRUMENTO TENÍA TRES HUECOS PROPIOS, y los tres se veían idénticos a un árbol sano.** (1) El censo enumeraba `*_test.go` y nada más, así que «98,5 % del árbol» era una propiedad de los archivos de prueba: `cmd/musubi/precheck.go` llevaba dos anclas que no contaba **ni podía contar**, y una era la única promesa de `TestPrecheckNoAbreLaBaseSiNoLeToca` (#619). (2) La guarda que corre el censo en CI afirmaba sobre dos de sus cuatro canales de alarma —`Huerfanas` y `Quejas` salían sólo por el CLI—, y se midió: el censo denunciaba una directiva muerta y `go test` pasaba en verde (#620). (3) Las cuatro categorías en que se parte el censo **no partían**: un ancla con queja y sin directiva no entraba en ninguna, que es una quinta categoría que nadie nombra (#620).

**Y UN DEFECTO QUE EL ARREGLO DESTAPÓ, del mismo día**: `aviso_test.go` tenía dos anclas en un bloque y las cuatro directivas de la PRIMERA quedaron un renglón por DEBAJO de la segunda, que lleva `no_mecanizable` — la exención devuelve temprano y se las tragó en silencio. El ancla figuraba «EN PROSA Y NADA MÁS» con su sabotaje escrito tres renglones más abajo, y el autor hasta había anotado que «tenían que ir ACÁ y no después». La nota estaba, la denuncia no.

**LO QUE NO CIERRA ESTE CABO, y por eso se abre A131:** llegar al 98,6 % ejecutable **no dice nada sobre si las guardas son buenas**. El arnés mide que el corte declarado encienda, no que no haya otro camino.


**2026-09-21 · A129 CERRADO — EL TRINQUETE DE TLS QUEDÓ PRENDIDO, Y LA RECETA QUE EL REPO ENSEÑABA ROMPÍA EL CEREBRO.**

`MUSUBI_EXIGIR_TLS=1` está en la unidad, instalado y corriendo (#601). El cerebro escucha **sólo en `127.0.0.1:7717`**, el TLS lo termina `tailscale serve` por delante, `/mcp` por el proxy contesta 401, y los cuatro agentes laten. La corrida de la unidad, hecha a mano para verificar el despliegue, salió `Result=success` con el veredicto verde entero.

**LO QUE AUTORIZA A PRENDER UN TRINQUETE ES MEDIR QUE NO CAMBIA NADA, y ésa es la parte reutilizable.** El verificador se corrió contra producción con la perilla en 0 y en 1: **75 líneas y EXIT=0 las dos, diff vacío.** La rama que gana hoy —proxy delante + cerebro en loopback— da VERDE *sin consultar la perilla*, así que prenderla no acusa a nadie; lo que compra es el día que alguien revierta. Prender un trinquete el día que ya cuesta algo es cómo se apaga un canal: queda en rojo todos los días por una postura decidida y alguien aprende a leer el informe salteando los rojos conocidos. **Se prende el día que no cuesta nada, que es el único día en que se puede.**

**ARREGLAR EL MENSAJE DEL INSTRUMENTO NO ARREGLÓ LA RECETA, y esto es lo que más caro salía.** El mensaje del verificador se corrigió el 2026-09-19 (mandaba poner el TLS adentro del cerebro, que es por qué nadie miró `tailscale serve`). Pero la misma receta seguía escrita en **otros tres lugares**: la unidad, `deploy/README.md` y el comentario de `tls_perilla_test.go`. Los dos primeros mandaban poner `tls_cert_file`/`tls_key_file` en el config del cerebro y **SACAR `allow_insecure_token`** — y con el TLS terminado por delante el cerebro recibe HTTP en claro por loopback, así que **`allow_insecure_token: true` TIENE QUE QUEDAR**: sacarlo lo deja rechazando a su propio proxy. La copia más cara es la de la unidad, porque está **al lado de la perilla**, que es justo donde mira quien va a cambiarla. **Regla:** al corregir el mensaje de un instrumento, grepear la FRASE que el mensaje enseñaba, no el nombre de la variable — las copias no citan al instrumento, repiten su contenido.

**LA GUARDA QUEDÓ CLAVADA EN `=1`, no pidiendo que la línea exista.** En producción la vuelta atrás la caza `ExigenciaDeTLSApagada`, pero recién a la hora y sólo si el latido sigue llegando; en el PR se caza donde la vuelta atrás se escribe. Importa porque bajarla a 0 **no rompe nada visible**: el verificador deja de mirar el transporte y sale verde igual. Sabotaje corrido: con la perilla en 0 da ROJO en `tls_perilla_test.go:60` —la aserción nueva, no la vieja ni un build roto—, control verde antes y archivo restaurado idéntico después.

**EL TRINQUETE SE ARMÓ, Y ESTÁ MEDIDO ANTES Y DESPUÉS.** `max_over_time(musubi_verificacion_tls_exigido[30d])` pasó de **0 a 1**: mientras valía 0 el segundo término de la `expr` era falso y la alerta **no podía disparar nunca**. Ahora, por 30 días, bajar la perilla la hace sonar a la hora.

**Y CASI REPORTO LO CONTRARIO.** Para comprobar que el trinquete no fuera inerte consulté la serie con una consulta **instantánea**: 0 series, y estuve por escribir «armarlo no sirve». La serie se empuja cada 6 h y se pone rancia a los ~5 min, así que una instantánea no puede verla el 98,6 % del tiempo. Con el instrumento que usa la alerta —`last_over_time(...[7d])`— había 32 muestras en 7 días. **Para auditar una alerta, medí con la expresión de la alerta**; y ante un vacío, separá las tres causas con `count_over_time`: nunca existió, existió y murió, o está viva y rancia.

**EL DESPLIEGUE TIENE DOS MITADES Y UNA NO SE ACTUALIZA SOLA.** El checkout del vigía (`/home/davantis/musubi-vigia`) hace `git checkout --detach origin/main` en cada corrida; **el archivo de unidad instalado en `~/.config/systemd/user/` NO**, hay que copiarlo expandiendo `@REPO@` hacia la ruta que la propia unidad declara en `WorkingDirectory=`. O sea que un cambio de repo a un `.service` es **inerte** hasta que alguien lo instala — y mientras tanto el verificador lo canta ROJO, porque compara las unidades byte a byte. Lo mismo con `musubi-alerts.yml`, que se compara por sha contra el servidor: **un cambio de COMENTARIO también pide redespliegue** (`cat >`, nunca `cp`, por la etiqueta `container_file_t` del bind-mount). Los dos son sin root.

**LO QUE SIGUE ABIERTO Y NO ES DE ESTE CABO:** el Funnel público en `:8443` → `127.0.0.1:5081`, que sale a internet y no al tailnet; y `trusted_proxies` sin configurar en el cerebro, que hace que todo el tráfico por TLS se audite como `127.0.0.1`.

**2026-09-20 · A127 CERRADO — LA COMPUERTA CONSTRUYE EL COMANDO, ASÍ QUE YA NO HAY QUE ADIVINAR QUÉ ES UNA SHELL.**

El cabo pedía una cosa concreta y fijaba su propio criterio de éxito: *«si después del cambio pregunta una sola cosa, convergió; si sigue preguntando N, se enumeró»*. Hoy pregunta una sola cosa. `Exigir`, `Portable` y `Unix` devuelven una `Compuerta`, y el `*exec.Cmd` de una shell **sólo** se consigue como método de ella; `guiones.Herramienta` cubre lo que no es shell (`git`, `go`, `df`, el propio binario de prueba). Con eso, a la guarda le queda `TestNingunaPruebaLanzaUnProcesoPorFueraDeLaCompuerta`, que pregunta si alguien nombró `exec.Command` y **no interpreta ni un argumento**.

**LO QUE CAMBIÓ NO ES LA RESPUESTA SINO CUÁNDO SE PREGUNTA, y es lo reutilizable.** Las dos mitades de la equivalencia apoyaban en «¿ESTA llamada arranca una shell?» contestada sobre el árbol sintáctico, y así no converge: hay infinitas formas de escribir el nombre de un programa en Go, y por eso una ronda cerró once y aparecieron catorce. En el momento de EJECUTAR, ese nombre ya no es sintaxis: es un string. Ahí la pregunta se contesta mirándolo, y da igual si vino de un literal, de un `const`, de un campo de struct o de una concatenación. Las catorce formas y las que nadie escribió todavía colapsan en una. La otra mitad —«quien llama a la compuerta ejecuta un guion»— se mudó al mismo lugar: la `Compuerta` avisa en su `t.Cleanup` si la prueba terminó sin pedirle un comando.

**LA DISTINCIÓN QUE HACE QUE ESTA ENUMERACIÓN SÍ VALGA.** Quedó una lista escrita a mano (`losLanzadores` = `Command`, `CommandContext`) y otra (`LasShells`). No son la enumeración que fracasó: aquélla enumeraba **formas de escribir** un nombre, que son infinitas; éstas enumeran **funciones de la stdlib** e **intérpretes de guiones**, que son hechos del mundo. Y está medido sobre este repo: no hay `os.StartProcess`, ni `syscall.Exec`, ni literales `exec.Cmd{}` en ninguna prueba.

**LAS TRES FUGAS DEL CABO, MEDIDAS UNA POR UNA Y NO ARGUMENTADAS.** (1) La compuerta adentro de un `if false` ya no es una fuga sino un **error de compilación** —`undefined: compuerta`—, porque la variable no sale del bloque. (2) La shell nombrada por un `const` de paquete y (3) la shell adentro de una tabla `map[string]func(*testing.T)` quedan **nombradas con archivo y línea**: se sembraron las dos en un `_test.go` real, `git add` incluido, y la guarda las acusó; el detector viejo era ciego a las dos.

**EL SABOTAJE TUVO QUE ELEGIRSE PARA QUE COMPILARA.** El primer intento —devolverle su `exec.Command` a `firmador_e2e_test.go`— dejaba `compuerta` declarada y sin usar, o sea rojo del build y no de la guarda. La directiva final agrega un `_ = compuerta` en la misma sustitución, y se apoya en que ese archivo **sigue importando `os/exec`** para un `LookPath`: en los demás, quitar el import fue parte del refactor y cualquier mutación ahí no compila.

**Y UNA TRAMPA QUE COSTÓ UNA CORRIDA ENTERA DE `internal/mcp`, anotada para el próximo.** La guarda de PowerShell (`TestNingunPowerShellDeDeployEscapaComillasConBarra`) **expande los slices de cadenas a sus elementos** para poder leer un `exec.Command("powershell", args...)`. Mi `LasShells` lleva `"powershell"` en el medio, así que un `strings.Join(LasShells, ", ")` en un mensaje de error se le parecía a una invocación con argv: encontraba el literal seguido de más argumentos, no hallaba ningún `-Command` y acusaba «NO PUDE LEER EL GUION». **No es un defecto de esa guarda**: su red es ancha a propósito, porque prefiere un falso positivo ruidoso a un falso negativo mudo, y en eso tiene razón. El que cedió fue el mensaje —nombra el identificador en vez de enumerar—, y el porqué quedó escrito arriba de `LasShells` para que nadie devuelva el `Join` «para que el mensaje sea más útil».

**EL CONTROL DE LA GUARDA NO SALE DEL ÁRBOL, a propósito.** Una guarda que espera CERO escribe igual «medí y no hay» que «no pude medir». El reconocedor se prueba contra dos fuentes que viven en la propia función —una que lanza dos procesos, otra que usa el ayudante— antes de mirar un solo archivo del repo.

**MEDIDO:** 50 llamadas a `exec.Command`/`CommandContext` en pruebas → **0 directas**; 665 archivos de prueba parseados, 39 lanzamientos por el ayudante. 23 sitios de shell y 27 de herramienta convertidos en 33 archivos, con la `Compuerta` hilada como argumento por cinco helpers compartidos (`correrArnes`, `correrVerificador`, `correrVerificadorConUnidades`, `correrVerificadorConEsquema`, `correrLatido`). El detector viejo —grafo de llamadas, dominancia, `esLiteralDeShell`— se borró entero: 181 líneas menos en `compuerta_test.go`. Y la rama `fix/la-compuerta-se-pregunta-si-gatea`, que quedó sin PR, **ya estaba entera en main por squash**: no tenía nada que rescatar.

**2026-09-20 · A128 CERRADO — EL ÁRBOL LO DICE GIT, Y AHORA NO HAY DÓNDE ESCRIBIR LO CONTRARIO.**

Los doce sitios están convertidos y el enumerador vive en `internal/arbol`, que es un paquete y no un ayudante de pruebas — ésa era la razón por la que la lección había quedado en un solo lugar: un helper de `_test.go` no cruza paquetes, y los sitios estaban en cuatro. **Lo que cierra el cabo no son las doce conversiones sino `TestNingunaPruebaAveriguaQueHayEnElRepoCaminandoElDisco`**: pregunta UNA cosa sobre el árbol entero en vez de doce, así que el `filepath.WalkDir` número trece no puede nacer sin que alguien se entere. El criterio de A127 se cumple: después del cambio la guarda pregunta una sola cosa.

**LA REGLA SE PLANTEÓ AL REVÉS DOS VECES ANTES DE CONVERGER, y eso es lo reutilizable.** La primera versión pedía que la raíz saliera de un `t.TempDir()` y acusó al único caso sano —el arsenal recorre el árbol que le devuelve su propio ayudante, que ES un TempDir pero no lo dice con esa palabra—. Preguntar «¿es de los permitidos?» obliga a enumerar todas las formas de construir un árbol propio; preguntar «¿sube al repo?» tiene una sola forma, que es la que se quiere prohibir. La segunda versión resolvía un solo salto de indirección y dejaba pasar dos sitios reales (`d ← dirs ← Glob(Join(raiz…))` y `raiz ← raices ← []string{Join(".."…)}`): resolver sólo la asignación del sitio de la llamada es enumerar profundidades, la misma trampa un piso más abajo. La tercera propaga por punto fijo y se frena en las llamadas que no son de `filepath` — porque que una función RECIBA algo del repo no vuelve del repo a lo que DEVUELVE.

**EL NÚMERO SALIÓ DOS VECES POR CAMINOS DISTINTOS**: 12 contados a mano leyendo cada sitio, y 12 acusados por la guarda terminada. Los dos refutadores que habían medido esta familia dieron 4/6 y 5/7, los dos cortos, porque auditaron dentro de la lista de siete archivos que les pasaron sin preguntar de dónde salía.

**LA DIRECCIÓN DEL DAÑO NO ERA LA MISMA EN TODOS.** Once fallaban hacia el falso ROJO —un `.go` sin trackear, o las copias enteras del repo bajo `.claude/worktrees/`, que uno de los sitios documentaba como «129 culpables que no existen»—. Pero `pruebasDelArbol` fallaba hacia el falso VERDE, y es el que decide si una cita del registro apunta a una prueba que existe: el nombre de una prueba borrada seguía apareciendo mientras viviera en una copia vieja, así que la cita fantasma pasaba. Y sólo en la máquina que tuviera esa copia.

**Y LA GUARDA SE COMIÓ SU PROPIA MEDICINA AL VERIFICARLA**: el primer sabotaje fue un `_test.go` nuevo con un recorrido del repo, y la guarda NO LO VIO — el archivo estaba sin trackear, y este barrido deriva de `git ls-files`. Con `git add` sale roja nombrando archivo, línea y función. Para el repo, un archivo sin `git add` no existe; también cuando el archivo es tu sabotaje.

Lo que decía la fila cuando se abrió:

**Medido el 2026-09-19**: doce sitios en diez archivos de prueba recorren la raíz del repo con `filepath.Walk`/`WalkDir` en vez de derivar de `git ls-files` — en `internal/guiones`, `internal/mcp` (custodia, specs-sin-cabos, pruebas-que-no-corren, ssh-stdin, citas-de-cabos), `internal/memory` e `internal/config` (tres sitios en dos archivos). Un décimotercer sitio, el del arsenal, recorre su propio `t.TempDir()` y NO es candidato: ahí el disco ES la pregunta correcta. **Falla en las dos direcciones y las dos están medidas**: un `.go` sin trackear pone roja una guarda por un archivo que el repo no contiene —y sólo en local, porque el runner hace checkout limpio—, y al revés, un archivo que quedó en un worktree viejo la pone VERDE sobre una cita fantasma. **LO QUE HACE ESTE CABO DISTINTO ES QUE EL ARREGLO YA EXISTE A MEDIAS**: `archivosDelRepo` deriva de `git ls-files` y lleva el argumento entero escrito arriba —«SE LE PREGUNTA A GIT Y NO AL DISCO, Y ESO NO ES ESTILO: ES DÓNDE EMPIEZA Y TERMINA EL REPO»—, con sus dos razones: una lista de exclusiones a mano no converge, y el veredicto dependía de la máquina. Alguien hizo esa conversión en UN enumerador y los otros doce sitios nunca se enteraron. Es la forma dominante de este repo, a escala. **LO QUE NO HAY QUE HACER ES CERRARLOS UNO POR UNO**: es el mismo error que A127 documenta, y acá sale más barato evitarlo porque la pieza correcta ya está hecha. La salida es mover ese enumerador a un lugar que los cinco paquetes puedan usar —hoy vive en un archivo de prueba de `internal/mcp` y un helper de prueba no cruza paquetes—, convertir los doce, y agregar UNA guarda que prohíba `filepath.Walk` sobre la raíz del repo en pruebas. El criterio para saber si sirvió es el de A127: si después del cambio la guarda pregunta UNA cosa, convergió; si sigue preguntando N, se enumeró. **Y UNA TRAMPA DE CONTEO QUE VALE MÁS QUE EL CABO**: dos revisores independientes contaron esta misma familia y dieron 4 archivos/6 sitios y 5/7, cada uno acusando al otro de quedarse corto. Los dos midieron bien DENTRO de la lista de siete archivos que les habían pasado, y ninguno preguntó de dónde salía esa lista. Al pedir una verificación hay que dar el CRITERIO, no la lista: una lista se audita hacia adentro y nunca hacia afuera.

**2026-09-16 · A99 CERRADO — EL REDESPLIEGUE QUE ESTA FILA ESPERABA YA ESTABA HECHO, Y EL MOTIVO LLEGA HASTA `musubi_fleet_list`.**

Cuando el agente reporta `puede_preguntar = false`, el cerebro **guarda el booleano y TIRA el motivo**. `MotivoNoPreguntar` viaja en el latido (`internal/mcp/fleet_http.go`), se usa para una línea de `logx.Info` «una vez por máquina» (`:332`) y **no se persiste en ninguna columna**. Así que `musubi_fleet_list` muestra `puede_preguntar: false` y nada más, y a la pregunta «¿por qué esta máquina no puede preguntar?» el sistema no contesta: hay que grepear el journal de `musubi-server` buscando una línea que se escribió UNA vez, quizá hace semanas, en un log que rota. **Medido el 2026-09-05 persiguiendo A94**: para saber por qué `gio` no puede preguntar hubo que leer `cmd/musubi/avisador_windows.go` y DEDUCIR que corre en la sesión 0, en vez de preguntárselo al sistema — que lo sabe, porque el agente se lo dijo. **Los tres motivos posibles se arreglan distinto** y por eso el campo existe: no hay escritorio (nada que hacer), falta la herramienta de diálogo (instalar un paquete), o el agente corre como servicio (cambiar el lanzador). Sin el motivo, los tres se ven idénticos desde afuera. Es la misma familia que A88 —una tormenta de 401 que el sistema no podía atribuir— y que A95: **el sistema SABE, y lo que sabe no llega a ningún ojo**. La salida es una columna y su campo en `musubi_fleet_list`, pero cuesta una migración de esquema y un redespliegue del cerebro, así que la decisión de cuándo es de gio. **2026-09-05 — CERRADO. Sí valía, y no por una razón sino por dos.** La migración 47 agrega `devices.motivo_no_preguntar` junto con el `token_fuente` de A102, porque son el MISMO defecto: dos hechos que el agente reporta en el latido, que se usan para una línea de log «una vez por máquina», y que no se persisten. Cuando se registró esto había una sola razón para pagar una migración; con A102 hubo dos, y una migración que cierra dos cabos es más fácil de defender que dos migraciones. El motivo se guarda cuando VIENE y **se borra cuando la máquina pasa a poder preguntar** —dejar un «corre como servicio» sobre una máquina que ya no lo hace es peor que no tenerlo— y viaja en `musubi_fleet_list` sólo cuando hay algo que decir. Falta el redespliegue del cerebro. **2026-09-10 — EL NÚMERO DE ESQUEMA QUE ESTA FILA MANDA DESPLEGAR YA NO ES EL SUYO.** Verificado contra `internal/memory/migrations.go` en `f9be15a`: la migración **47** de hoy es `panel_con_modelo_y_evidencia`, y `devices.motivo_no_preguntar` vive en la **50** (`lo_que_el_agente_dijo_y_se_tiraba`, junto con el `token_fuente` de A102) porque la **52** (`reparar_la_bifurcacion_de_47_y_48`) tuvo que reparar una bifurcación entre main y flota. El repo siguió avanzando de esquema desde entonces. O sea que el pendiente no cambió —falta el redespliegue del cerebro— pero el número contra el que se verifica sí, y con el viejo la comprobación mentiría en la dirección tranquilizadora: una base parada en 47 tiene ese número y NO tiene la columna. **2026-09-16 — EL BLOQUEO QUE ESTA FILA DECLARA ESTÁ SATISFECHO, Y SE MIDIÓ EN EL SERVIDOR, NO SE SUPUSO.** `deploy/verificar-despliegue.sh` corrido hoy contra `musubi-server` —vía `musubi-comparar.service`, que es el instrumento que el repo tiene para esto y ya corre por timer— contesta **«✔ la base está en el esquema 57, que es al que apunta el binario»**. Ese chequeo no lee nada local: saca el número del binario del cerebro con `musubi version --esquema` y el de la base leyendo los bytes 60-63 de `/home/musubi/musubi-brain/.musubi/memory.db`, los dos EN EL SERVIDOR. Y 57 es también la última migración del repo (`expansion_como_relevancia_elegida`). La columna `devices.motivo_no_preguntar` entra en la migración **50**, así que a esquema 57 YA EXISTE. **LO QUE NO SE VERIFICÓ, Y POR ESO NO SE CIERRA LA FILA**: que el dato VIAJE hasta la herramienta. La columna existe, el código que la escribe y la expone está en el repo, pero comprobar que `musubi_fleet_list` la muestre para cada máquina es una consulta AL CEREBRO CENTRAL, y el MCP de esta sesión es el cerebro LOCAL (su `musubi_fleet_list` devuelve la flota vacía, que es correcto: acá no hay flota). Queda como el único paso pendiente, y es una lectura, no un despliegue. **2026-09-16 · LA CADENA ENTERA VERIFICADA, ESLABÓN POR ESLABÓN.** (1) El servidor corre el esquema **57** —medido con `verificar-despliegue.sh` contra `musubi-server`, que lee el binario y el header de la base ALLÁ—, y las columnas entran antes (50 y 51). (2) `internal/memory/devices.go` las trae en `columnasDevice`. (3) `internal/mcp/methods_fleet.go` las expone en `musubi_fleet_list`, y **sólo cuando no están vacías**, que es lo correcto: un campo vacío que igual sale se lee como un hecho. (4) Y el eslabón que no se puede fingir: `verificar-cobertura`, que DERIVA del Prometheus del servidor, reporta estas dimensiones como **cubiertas en las tres máquinas Tier A** y las declara como límite estructural sólo en `altura-db`, que es Tier B y no corre agente. Una dimensión no puede figurar cubierta si su serie no existe. **Para A99 en concreto**: `devices.motivo_no_preguntar` (migración 50) existe en el servidor, el almacén la lee y `methods_fleet.go` la publica. La pregunta que esta fila quería poder hacer —«¿por qué esta máquina no puede preguntar?»— ya tiene dónde contestarse sin grepear un journal que rota. **Lo único que no se hizo es una consulta en vivo al cerebro CENTRAL**, porque el MCP de una sesión local es el cerebro LOCAL; se cierra sobre la cadena verificada y no sobre una corrida de la herramienta.


**2026-09-16 · A102 CERRADO — EL REDESPLIEGUE YA ESTABA HECHO, Y LA SERIE QUE «NO LEÍA NINGUNA ALERTA» HOY TIENE LA SUYA.**

`deploy/agente-windows.ps1` genera el lanzador con `set MUSUBI_DEVICE_TOKEN_FILE=<ruta>`, y su comentario explica por qué se cambió: «Antes era `set /p MUSUBI_DEVICE_TOKEN=<"$tokenFile"`, y eso metía la credencial en el ENTORNO del proceso […] el `set /p` corre una sola vez, al arrancar, así que el agente no podía adoptar el token nuevo que el cerebro le ofrece en la respuesta del latido: **la rotación en caliente vencía siempre**». **Medido el 2026-09-05 leyendo el archivo en la máquina**, el `agente.cmd` de `davantis-1` tiene la forma VIEJA: `set /p MUSUBI_DEVICE_TOKEN=<"…\device.token"`. O sea que el arreglo existe en el repo y no llegó a la máquina. **Y no es un olvido de una vez: es estructural.** `agente.cmd` lo escribe SÓLO el instalador (`agente-windows.ps1`), y el actualizador (`actualizar-agente-windows.sh`) refresca el binario y `cambiar-agente.cmd` —con este argumento textual en su propio paso 4/5: «el de la máquina puede ser viejo»— **y nunca el lanzador**. El mismo razonamiento, aplicado a un archivo y no a su hermano de al lado. Tres consecuencias, todas vivas hoy en esa máquina: (1) el token queda en el entorno del proceso, que es EXACTAMENTE el mecanismo de A88 —un proceso con una credencial revocada que arreglar el archivo no alcanza a corregir—; (2) la rotación en caliente no puede completarse, que es lo que ya estaba anotado como síntoma sin causa identificada; (3) `set /p` lee SÓLO LA PRIMERA LÍNEA, así que el formato multi-token del archivo —la lista —con el más VIEJO primero, que se apendea—, que existe para que una rotación tenga fallback— nunca le llega al agente. Se cruza con A101: el repo decidió «el archivo gana porque es el único que puede rotar», y en esta máquina el lanzador convierte el archivo en variable antes de que el binario pueda elegir. **Lo que falta decidir es dónde va el arreglo**: (a) que el actualizador reescriba `agente.cmd` como ya reescribe `cambiar-agente.cmd` —barato, y cierra el caso general—; (b) que el agente DETECTE que llegó por variable y lo diga en el latido, para que esto sea visible en `musubi_fleet_list` en vez de haber que leer un `.cmd` en cada máquina; o (c) las dos. La (b) es la que convierte esto en medible para las otras máquinas: hoy no sé si `gio` tiene la misma deriva y no puedo saberlo sin leerle el disco. **2026-09-05 — EL ACTUALIZADOR YA LO REFRESCA (musubi-81).** `actualizar-agente-windows.sh` gana un paso 5/6 que migra `agente.cmd` EN EL LUGAR: cambia sólo la línea del token y deja respaldo en `agente.cmd.antes-de-la-ruta`. Se migra y no se regenera porque el lanzador lleva valores propios de la máquina —`MUSUBI_BRAIN_URL`, `MUSUBI_ALCANCE`, la ruta del token, la del binario— que el actualizador no conoce. Si ya trae la forma nueva no toca nada; si no tiene ninguna de las dos, **se para y muestra el archivo** en vez de adivinar. Va ANTES del swap para que el reinicio del agente lo tome. Guarda en `TestElActualizadorTambienRefrescaElLanzador`, con su sabotaje corrido. **2026-09-05 — CERRADO POR LOS DOS LADOS, y cada mitad la hizo una sesión distinta.** **(a) EN LA MÁQUINA**: el actualizador arreglado de la otra sesión corrió y migró el lanzador. Medido después: `set MUSUBI_DEVICE_TOKEN_FILE=C:\Users\Administrator\AppData\Local\Musubi\device.token`, ya no `set /p`. **(b) EN EL CÓDIGO, que es lo que evita que vuelva a pasar sin que nadie lo note**: el agente ahora REPORTA de dónde salió su credencial (`token_fuente`, derivado de `credencial.ruta` y no de una segunda mirada al entorno), el cerebro lo guarda —migración 47, junto con el `motivo_no_preguntar` de A99, porque son el mismo defecto— y lo expone en `musubi_fleet_list` (`token_fuente` + `token_rotable`) y como serie `musubi_fleet_device_token_rotable`. Con eso «¿qué máquinas de la flota no pueden rotar?» deja de ser una lectura de disco por máquina y pasa a ser una consulta. **EL VACÍO ES UN TERCER ESTADO Y ES LA PARTE QUE IMPORTA**: un agente viejo no manda el campo, y leer su silencio como «no puede rotar» acusaría a la flota entera de un defecto que nadie midió — la serie está AUSENTE cuando no se sabe, porque un 0 ahí es una acusación concreta. Seis sabotajes verificados, incluido el más importante: el dato guardado y NO expuesto, que es el defecto exacto de A99. **FALTA UN REDESPLIEGUE DEL CEREBRO** (el binario declara esquema 47) para que la columna exista; hasta entonces la flota reporta y el cerebro sigue tirando el dato. Y una anotación de método: los dos métodos de enumeración que se usaron para medir esto —`Get-Process musubi` y `Win32_Process -Filter "Name='musubi.exe'"`— **PIERDEN un proceso corriendo desde `musubi.exe.viejo`**, que es el caso central del zombi: su ProcessName es `musubi.exe` (se quita sólo la última extensión) y su `Name` de CIM es `musubi.exe.viejo`. Medido el contraste: 14 procesos por nombre contra 3 filtrando por `ExecutablePath`, que es el único robusto y además excluye la app de escritorio por construcción. **2026-09-05, ANOTACIÓN DE `musubi-e0` SOBRE LA MITAD QUE SÍ QUEDÓ ENTREGADA:** la serie `musubi_fleet_device_token_rotable` **no la lee ninguna alerta ni ninguna recording rule** — cero apariciones fuera del código que la emite (`fleet_prometheus.go` y `methods_fleet.go`), verificado por grep sobre los `.yml` y los `.go`. La pregunta «¿qué máquinas no pueden rotar?» SÍ se puede hacer, pero por la herramienta (`musubi_fleet_list` trae `token_fuente` y `token_rotable`), no por el plano de alertas. Es temprano y probablemente deliberado, pero es exactamente la forma de A93 —una serie que existe y nadie consume, que se ve igual que una que se dejó de exportar— así que queda DICHO en vez de olvidado: si va a quedar sin consumidor, es una decisión; si no, falta la regla que la mire. Medición del día en que se estrenó: `musubi-server` fue el primer hallazgo de la propia función —`token_fuente=variable`, `rotable=false`— por el `MUSUBI_DEVICE_TOKEN=$(cat …)` de su unidad, y quedó corregido con un drop-in que lee el archivo. **2026-09-10 — MISMO ARRASTRE QUE A99, Y POR LA MISMA MIGRACIÓN.** `devices.token_fuente` no está en la 47: está en la **50**, después de que la **52** reparara la bifurcación de 47/48. El repo siguió avanzando de esquema y el cerebro sigue sin redesplegar, así que lo que falta es lo mismo de siempre contra un número distinto. **2026-09-16 — EL BLOQUEO QUE ESTA FILA DECLARA ESTÁ SATISFECHO, Y SE MIDIÓ EN EL SERVIDOR, NO SE SUPUSO.** `deploy/verificar-despliegue.sh` corrido hoy contra `musubi-server` —vía `musubi-comparar.service`, que es el instrumento que el repo tiene para esto y ya corre por timer— contesta **«✔ la base está en el esquema 57, que es al que apunta el binario»**. Ese chequeo no lee nada local: saca el número del binario del cerebro con `musubi version --esquema` y el de la base leyendo los bytes 60-63 de `/home/musubi/musubi-brain/.musubi/memory.db`, los dos EN EL SERVIDOR. Y 57 es también la última migración del repo (`expansion_como_relevancia_elegida`). La columna `devices.token_fuente` entra en la migración **50**, así que a esquema 57 YA EXISTE. **LO QUE NO SE VERIFICÓ, Y POR ESO NO SE CIERRA LA FILA**: que el dato VIAJE hasta la herramienta. La columna existe, el código que la escribe y la expone está en el repo, pero comprobar que `musubi_fleet_list` la muestre para cada máquina es una consulta AL CEREBRO CENTRAL, y el MCP de esta sesión es el cerebro LOCAL (su `musubi_fleet_list` devuelve la flota vacía, que es correcto: acá no hay flota). Queda como el único paso pendiente, y es una lectura, no un despliegue. **Y SIGUE EN PIE LA ANOTACIÓN DE `musubi-e0`**: la serie `musubi_fleet_device_token_rotable` no la lee ninguna alerta. Vale la pena mirarla de nuevo ahora, porque A118 estrenó el patrón contrario —`TestLaSerieDelBuildTieneQuienLaLea` custodia que su serie tenga consumidor— y ese patrón es aplicable acá tal cual. **2026-09-16 · LA CADENA ENTERA VERIFICADA, ESLABÓN POR ESLABÓN.** (1) El servidor corre el esquema **57** —medido con `verificar-despliegue.sh` contra `musubi-server`, que lee el binario y el header de la base ALLÁ—, y las columnas entran antes (50 y 51). (2) `internal/memory/devices.go` las trae en `columnasDevice`. (3) `internal/mcp/methods_fleet.go` las expone en `musubi_fleet_list`, y **sólo cuando no están vacías**, que es lo correcto: un campo vacío que igual sale se lee como un hecho. (4) Y el eslabón que no se puede fingir: `verificar-cobertura`, que DERIVA del Prometheus del servidor, reporta estas dimensiones como **cubiertas en las tres máquinas Tier A** y las declara como límite estructural sólo en `altura-db`, que es Tier B y no corre agente. Una dimensión no puede figurar cubierta si su serie no existe. **Y LA ANOTACIÓN DE `musubi-e0` QUEDA RESUELTA, que era la mitad que seguía viva.** Decía que `musubi_fleet_device_token_rotable` no la leía ninguna alerta ni ninguna recording rule. Hoy la lee **`CredencialQueNoPuedeRotar`** (`deploy/musubi-alerts-flota.yml`), con `for: 6h` y excluyendo las máquinas caídas y las que están en mantenimiento —o sea que no grita sobre una máquina que no puede contestar—. El comentario que la precede registra la historia con todas las letras: «existe desde A88 y NO LA LEÍA NINGUNA REGLA». La serie dejó de ser una de las de A93.


**2026-09-16 · A118 CERRADO POR #544, Y NO POR DONDE ESTA FILA APUNTABA — LA SALIDA FUE AGREGAR LA SEGUNDA PREGUNTA, NO ARREGLAR LOS DOS COMPARADORES.**

`verificar-despliegue.sh` recorta con `${VER_VIVA%%-*}` y `internal/fleet/version.go-40` hace `if i := strings.IndexAny(v, "-+"); i >= 0 { v = v[:i] }`. `VersionDelAgenteDifiere` (`version.go-82`) compara los núcleos y alimenta `fleet_prometheus.go`. **Medido el 2026-09-08 con las cadenas reales de esta PC**: `0.131.0-flota.b97a81c` (61 commits atrás) y `0.131.0-flota.d6f623d` (20 atrás) dan los dos núcleo `0.131.0` contra el `0.131.0` del repo → `difiere=false`. **2 de 2 comparadores tiran justo el dato que decide**, y vale para las tres máquinas de la flota, no sólo para ésta. Es la causa mecánica de que A77 se repita sin que nada lo diga. **2026-09-16 — CERRADO EN EL REPO POR #544 (otra sesión). La fila se actualiza midiendo el árbol, no repitiendo su mensaje de commit, y al medirlo aparece que el arreglo NO es el que esta fila proponía.** Lo que esta fila pedía, leído literalmente, era que los comparadores dejaran de tirar el sufijo. **Eso no se hizo, y está bien que no se haya hecho**: `NucleoDeVersion` tiene una prueba, `TestDosCommitsDelMismoReleaseNoSonUnAgenteAtrasado`, que declara como SABOTAJE exactamente eso —comparar las cadenas completas— porque el binario del cerebro se redespliega varias veces por día y la serie se pasaría la vida en 1. O sea que la fila describía bien el SÍNTOMA y mal el REMEDIO: «no distingue dos builds del mismo release» y «tiene que comparar cadenas completas» no son la misma frase. **LO QUE SE HIZO FUE SEPARAR LAS DOS PREGUNTAS**: `fleet.BuildDelAgenteDifiere` (`internal/fleet/version.go`) convive con `VersionDelAgenteDifiere` sin tocarla, y sale por su propia serie `musubi_fleet_device_agent_build_stale`, con las MISMAS dos reglas de ausencia que su hermana —no existe en las máquinas sin agente, ni cuando el cerebro no sabe su propia versión, porque sin referencia marcar a la flota entera sería culparla de un build propio—. Su ayuda avisa además que **se lee con un plazo largo**: un 1 recién aparecido es lo normal, lo que importa es que persista. **Y TRAE LA GUARDA QUE A102 PEDÍA A GRITOS DESDE OTRA FILA**: `TestLaSerieDelBuildTieneQuienLaLea` (`internal/mcp/build_stale_lector_test.go`) verifica que la serie nueva tenga consumidor —la alerta `AgenteConBuildViejo`, en `deploy/musubi-alerts-flota.yml`— y su sabotaje declarado es sacar esa alerta o bajarle el `for`. Es exactamente el defecto que A102 dejó anotado sobre `musubi_fleet_device_token_rotable`: una serie que existe y que nadie mira se ve igual que una que se dejó de exportar. Acá nació custodiada. **LO QUE SIGUE SIENDO CIERTO DE LA MITAD (a), Y ES DELIBERADO**: `verificar-despliegue.sh` sigue comparando sólo el NÚCLEO. No es un olvido — su `nucleo_de_version` es una reimplementación consciente del parser de Go (el verificador corre sin Go, a veces contra un servidor que no lo tiene) y el arnés custodia que las dos no diverjan vía `deploy/pruebas/version-parseable.sh`. O sea que ese guion no puede distinguir dos builds del mismo release, y la pregunta del build vive en el plano de la flota y no en el del despliegue. Si alguna vez hace falta allá, es un cabo nuevo y no éste.


**2026-09-16 · A119 CERRADO — LAS DOS MITADES ESTABAN ARREGLADAS DESDE EL 2026-09-15, INCLUIDA LA QUE ESTA FILA SEÑALABA COMO ESTRUCTURAL: LA GUARDA AHORA ABRE EL `.syso`.**

Son dos mitades del mismo camino y por separado cada una parece una molestia. **(1)** Los dos `.syso` están commiteados y congelados en `0.125.0.0` (`git log -1 -- '*.syso'` → `f80d1d0`, 2026-08-31) mientras `versioninfo.json` se actualizó en `3525075` (2026-09-03) y `VERSION` dice 0.131.0. Su guarda, `cmd/musubi/versioninfo_test.go`, lee `VERSION` contra `versioninfo.json` — **fuente contra fuente, jamás toca el archivo que se compila**. **(2)** `deploy/construir.sh` corre `"$SALIDA" version` fuera de un `if`, con `set -euo pipefail`: con `GOOS=windows` —que es como se arma el agente de las dos Windows desde acá— muere en «cannot execute binary file» DESPUÉS de escribir el binario y nunca llega a imprimir el sha256. **La técnica correcta ya está escrita en este repo**: `ci.yml-358` reconstruye `dashboard.bundle.js` y exige `git diff --exit-code`. Misma clase de artefacto, aplicada en 1 de 2. **2026-09-16 — VERIFICADO CONTRA EL ÁRBOL DE HOY: no quedaba trabajo, quedaba cerrar la fila.** Las tres afirmaciones se volvieron a medir una por una, porque un «esto está roto» de backlog es una hipótesis con fecha y ésta era del 2026-09-08. **(1) LOS `.syso` YA NO MIENTEN.** Leídos con `strings -el` sobre los bytes commiteados —no sobre metadata de git—, los dos declaran `0.141.0.0` y `VERSION` dice `0.141.0`. Los arregló `3704ae3` (2026-09-15), cuyo título es literalmente «el .exe de Windows declaraba una versión de dos releases atrás». **(2) `construir.sh` YA NO MUERE EN UNA COMPILACIÓN CRUZADA.** `"$SALIDA" version` está adentro de un `if` que compara `GOOS/GOARCH` contra `go env GOHOSTOS/GOHOSTARCH`; cuando no puede ejecutarlo lo dice y manda a verificar en la máquina destino, y el `sha256sum` salió del camino condicional, así que ahora se imprime siempre — que era el punto: el sha es lo único que el otro lado necesita. El comentario del guion deja escrito el porqué: «un guion que reporta fracaso cuando tuvo éxito es peor que uno que no reporta nada: enseña a ignorar su código de salida». **(3) Y LA MITAD ESTRUCTURAL —LA QUE IMPORTABA— TAMBIÉN ESTÁ, CON LA TÉCNICA QUE ESTA FILA NOMBRABA.** El reclamo era que `versioninfo_test.go` compara `VERSION` contra `versioninfo.json`, o sea FUENTE CONTRA FUENTE, sin tocar nunca el archivo que se compila; por eso los `.syso` pudieron quedar dos releases atrás con la guarda en verde. Hoy hay DOS cosas que lo cubren: el paso **«Los .syso corresponden a versioninfo.json»** del job `lint` del CI —que los REGENERA con `goversioninfo` pineado y exige `git diff --exit-code`, que es exactamente el patrón de `dashboard.bundle.js` que esta fila pedía aplicar al hermano— y `TestLosSysoDeclaranLaVersionDeVERSION` (`cmd/musubi/versioninfo_syso_test.go`), que **abre los `.syso` y lee sus cadenas UTF-16**. Esa guarda tiene dos detalles que valen: lleva su control de «¿medí algo?» (cero versiones encontradas es `Fatal`, no «coincide», porque un recurso ilegible se vería igual que uno correcto) y exige que **TODAS** las versiones del recurso sean la esperada y no que alguna lo sea, para que no pase un bump a medias de `FileVersion` y `ProductVersion`. Está declarada `no_mecanizable` con su motivo escrito —el sabotaje que muerde REGENERA un binario con `goversioninfo`, que no es una sustitución de texto y el arnés sólo sabe hacer eso— y con su rojo corrido a mano el 2026-09-15.


**2026-09-16 · A122 CERRADO — EL RESCATE AGUANTÓ, Y LA ÚNICA PIEZA QUE QUEDABA PENDIENTE —HACER CONFIGURABLE EL TECHO POR PROYECTO— LA RE-DERIVÓ OTRO EN `4a39a19`, COMO ESTA FILA PREDECÍA.**

Medido el 2026-09-08. **(1)** `d7fe6b3` (`ola0/techos-export`) aporta la perilla `services_per_project_export` con su `EffectiveServicesPerProjectExport` y el caso «negativo = sin techo», más `fleet_export_techos_test.go` (283 líneas). **Verificado: ninguna de las dos cosas existe en `feat/control-de-flota`**, y la rama está en 0 remotos. Su base es `d32c0d6`, a 183 commits, y toca `fleet_prometheus.go`, que A116 reescribió: **no se mergea sin rebase**. **(2) LA MITAD DE LOS WORKTREES QUEDÓ CERRADA EL 2026-09-08 Y SE CUENTA ACÁ PARA NO REABRIRLA**: cinco worktrees tenían su árbol en un estado MÁS VIEJO que su propio HEAD con el rollback en el ÍNDICE —`f26-3` (−1349), `f26-6` (−1225), `f26-4` (−797), `f26-5` (−290), `f26-2` (+103)—, así que un `git commit -a` ahí revertía el aporte y dejaba la rama con cara de estar al día. **La auditoría había contado TRES; eran CINCO** (`f26-5` tiene la misma forma y nadie lo había mirado), que es otra vez la guarda en N-1 de N. Antes de tocar nada se archivaron los 9 blobs que no existían en `.git` (`.musubi/backups/rescate-worktrees-20260908/`, con manifiesto de hashes verificado uno por uno), los 4 commits no contenidos en `feat` se empaquetaron en `ramas-no-mergeadas-20260908.bundle` y se fijaron en etiquetas `rescate/*`, y se podaron los 5 registros fantasma de `/tmp`. Después se corrió `git restore --staged --worktree .` en los cinco: **los 33 worktrees están hoy sin un solo cambio pendiente**. **LA DECISIÓN SE TOMÓ EL 2026-09-08: `d7fe6b3` SE DESCARTA, Y NO POR COSTO SINO PORQUE SU TRABAJO YA ESTÁ.** Al medirlo contra `feat` en vez de contra la nada, la diferencia real resultó ser mucho menor que las 373 líneas que decía el conteo: `internal/mcp/fleet_prometheus_servicios.go` tiene `const serviciosPorExportar = 2000`, **por proyecto** y con el recorte reportado (`truncado` → `renderTruncado` → serie `musubi_fleet_device_services_omitted`), más `fleet_prometheus_servicios_test.go` y `fleet_prometheus_truncado_test.go` (20 aserciones) y la alerta `InventarioDeServiciosIncompleto` encima. **Lo único que `d7fe6b3` tiene y `feat` no es que ese 2000 sea CONFIGURABLE** (`ServicesPerProjectExport` + `EffectiveServicesPerProjectExport`, con el caso `negativo = sin techo`). Rebasar 183 commits sobre un archivo que A116 reescribió, para ganar una perilla que nadie pidió todavía, es peor negocio que re-derivarla: **contra el código de hoy es un cambio de ~20 líneas** —campo en `FleetConfig`, su `Effective…`, y usarlo en vez de la constante—. El commit queda en `rescate/techos-export-d7fe6b3` y en `ramas-no-mergeadas-20260908.bundle` por si alguien quiere leerlo, no por si alguien quiere mergearlo. **LA LECCIÓN ES DEL MÉTODO, NO DEL COMMIT: «no está en la rama» y «hace falta» son dos preguntas distintas, y la auditoría contestó la primera creyendo contestar la segunda.** Aparte, sin urgencia: los 33 worktrees ocupan 607 MB de los 798 MB del repo y ninguno tiene trabajo único. **2026-09-16 — VERIFICADO PUNTO POR PUNTO, Y EL PENDIENTE SE CERRO SOLO.** (1) **Los artefactos de rescate siguen todos**: `.musubi/backups/rescate-worktrees-20260908/`, el bundle `ramas-no-mergeadas-20260908.bundle` (11.701.918 bytes) y las seis etiquetas `rescate/*`, incluida `rescate/techos-export-d7fe6b3`. Nada se evaporo en ocho dias. (2) **LA APUESTA DE ESTA FILA SE GANO.** La decision fue descartar `d7fe6b3` porque rebasar 183 commits para ganar una perilla salia peor que re-derivarla —«contra el codigo de hoy es un cambio de ~20 lineas»—. Medido hoy: `FleetConfig.ServicesPerProjectExport` existe (`internal/config/config.go`), con su `EffectiveServicesPerProjectExport()` y el caso **`negativo ⇒ sin techo`** que era justamente lo que `d7fe6b3` aportaba; `const serviciosPorExportar` **ya no existe** —la constante se fue, no quedo al lado—; lo lee `scheduler_flota.go` y lo custodian cuatro archivos de prueba (`fleet_export_techos_test.go`, `fleet_export_techos_cableado_test.go`, `config/fleet_test.go`, `config/fleet_techo_yaml_test.go`). Lo trajo `4a39a19`, y su comentario agrega el argumento que esta fila no tenia: **las DOS bocas del exportador leen el mismo numero**, porque con uno cada una truncarian distinto y `musubi_fleet_export_truncated` diria cosas diferentes segun por donde se mire. **O sea que re-derivar salio mejor que mergear, y ademas salio con mas razones.** (3) **LO QUE SI ENVEJECIO ES EL CONTEO DE WORKTREES, Y CRECIO 4x.** Donde la fila dice «33 worktrees, 607 MB de 798 MB», hoy hay **124 worktrees y 1,8 GB de los 2,6 GB del repo** (`.git` son 79 MB: o sea que el disco es casi todo copias del arbol, no historia). Con cambios pendientes hay **tres**, y ninguno es un rollback en el indice como los cinco de 2026-09-08: uno es trabajo vivo de otra sesion sobre `internal/fleet/version.go` (que es A118), otro un `.go` sin trackear de un workflow, y el tercero es el checkout principal con el `+x` suelto de `deploy/musubi-backup.sh` que arregla A117. **La forma peligrosa —arbol mas viejo que su propio HEAD— no reaparecio.** El crecimiento no es urgente pero ya no es el numero que esta fila dice, y un numero de backlog que nadie vuelve a medir es lo que hace que una fila cerrada parezca vigente.


**2026-09-16 · A124 CERRADO — EL TERCER TECHO TIENE PERILLA, SERIE Y AVISO: AL MEDIRLO APARECIERON UN 0 QUE EL ALMACÉN HABRÍA APRETADO EN SILENCIO Y EL RATCHET DEL ARNÉS HUECO.**

Medido el 2026-09-10 leyendo el código, no en la flota. `renderAprobaciones` (`internal/mcp/fleet_prometheus.go`) le pide al almacén las pendientes con `topeDeAprobacionesPorProyecto = 200`, y **el almacén aplica ese tope sobre el PROYECTO ENTERO mientras la compuerta por máquina corre después**, ya en el exportador (`visibles[sol.DeviceID]`). Con una credencial que ve pocas máquinas de un proyecto con más de 200 pendientes, la página entera puede no contener ni una solicitud visible: salen `musubi_fleet_approval_pending{project} 0` y `musubi_fleet_approval_wait_seconds{project} 0`, y el `# HELP` de esa serie dice literalmente «0 = no hay ninguna esperando». Es la misma familia que `kind="unreadable"` cerró para los otros dos techos: un no-medido que se lee como una medición. Lo que **sí** está bien y estaba mal escrito en el código: la espera más vieja NO se pierde nunca, porque la consulta es `ORDER BY creada ASC LIMIT ?` (`internal/memory/aprobaciones.go`) — con visibilidad total el único daño es que el conteo se clava en 200. **Por qué no entró en la ronda de guardas del 2026-09-10**: el arreglo no es una guarda sino un cuarto `kind` en `musubi_fleet_export_truncated` con su aviso —o aplicar el tope después de la compuerta—, y las dos cosas cambian el contrato de `/metrics` y del empuje OTLP. La alerta `ExportacionTruncada` no filtra por kind (y ahora hay una guarda que lo sostiene, `TestLaAlertaDeTruncadoNoFiltraPorKindYPorEsoCubreAlIlegible`), así que el día que se agregue el cuarto kind queda cubierto sin tocar la regla. **2026-09-16 — CERRADO, Y LA ELECCION ENTRE LAS DOS SALIDAS SE TOMO CON UNA MEDICION.** La fila proponia dos: (a) un cuarto `kind` con su perilla, o (b) aplicar el tope DESPUES de la compuerta. Se hizo (a). El motivo de descartar (b) no es el costo: es que mover la compuerta adentro de la consulta cambia la API de `AprobacionesPendientes`, que tiene otro llamador (`methods_aprobacion.go`), y ademas **no alcanzaria sola** — un proyecto con mas de N pendientes VISIBLES sigue recortando, y sin serie ese recorte no se ve. O sea que (b) sin (a) deja el mismo agujero mas chico. Queda anotado como mejora posible. **LO QUE SE ENTREGO**: `fleet.approvals_per_project_export` con su `EffectiveApprovalsPerProjectExport()`; `truncadoDeExport.Aprobaciones`, que se enciende cuando la pagina vuelve LLENA; y `kind="approvals"` en las tres series (`musubi_fleet_export_truncated`, `musubi_fleet_export_limit` y `musubi_fleet_export_usage`, esta ultima con el uso del PEOR proyecto, no el promedio). Cableado de punta a punta: YAML → config → `ConfigurarFlota` → campo del servidor → `/metrics`. **HALLAZGO 1, QUE DIO VUELTA EL DISENO DE LA PERILLA: el almacen lee un tope `<= 0` como 50, no como «sin techo».** `AprobacionesPendientes` hace `if tope <= 0 { tope = 50 }`. Copiar la convencion de la perilla hermana —`services_per_project_export`, donde negativo ⇒ sin techo— habria hecho que escribir `-1` **APRETARA** el techo de 200 a 50 en vez de sacarlo, y sin una sola linea que lo dijera. Por eso esta perilla NO tiene apagado: clampea a 200, el almacen nunca recibe desde aca un valor que vaya a reinterpretar, y no se abre una consulta sin `LIMIT`. La guarda sostiene la PROPIEDAD «nunca devuelve <= 0» sobre nueve entradas, no tres casos sueltos. **HALLAZGO 2: la boca OTLP no exporta aprobaciones**, asi que `Aprobaciones` no puede encenderse nunca por ese camino. NO se le agrego un cuarto `avisoMientras`: seria una senal PLANA, que quien la lee interpreta como «medi y no corto» cuando en realidad es «aca no se mide» — el mismo defecto que este cabo vino a cerrar, del otro lado. Queda dicho en un comentario, con la regla de que si algun dia el empuje exporta aprobaciones hay que agregar **el calculo Y el aviso, juntos**. **HALLAZGO 3, LATERAL Y EL MAS CARO: el ratchet del arnes estaba HUECO en main, y lo encontro el propio arnes.** `arnes -correr -paquete ./internal/mcp` dio 117 corridas, 116 en ROJO y UNA EN VERDE: `TestLaDeudaDeSabotajesNoCreceYElCorpusNoSePodre`. Su sabotaje agrega EXACTAMENTE UN ancla en prosa, asi que la guarda solo puede ponerse roja si `anclasEnProsaAlDia <= pendientes` — o sea que **queda hueca con cualquier holgura >= 1**. La deuda ya estaba en 623 (la bajo otro lote de 22 anclas que no ajusto el numero) contra un techo de 642, y `holguraDelTecho = 30` no se despierta hasta pasadas las 30: entre las dos condiciones del predicado hay **una ventana de 30 anclas en la que el ratchet no mide nada y tampoco se pone roja para avisarlo**. Bajado el techo a 623, el sabotaje vuelve a dar `LA DEUDA SUBIO: 624 anclas en prosa contra un techo de 623`. **Y UNA GUARDA VECINA QUE ENUMERABA DOS DE CUATRO**: `TestElTruncadoDelExportadorSaleComoSerieYNoComoComentario` lista `[]string{"projects", "services"}` — `unreadable` ya se le habia escapado y `approvals` tampoco la habria movido. La guarda nueva DERIVA el conjunto de `truncadoDeExport` por reflexion y exige que encender un campo encienda exactamente un punto, asi que la proxima dimension no puede nacer sin serie. **VERIFICADO**: las cuatro guardas nuevas dieron ROJO con su sabotaje y con motivos DISTINTOS, que es lo que descarta que se cubran entre si. Y un tropiezo propio del metodo: el censo subia +1 con 4 directivas escritas, porque el archivo de guardas era nuevo y **sin trackear** — el censo deriva de `git ls-files`, asi que para el no existia.


**2026-09-15 · A126 CERRADO — EL `exit 2` SE LLEVABA CINCO SECCIONES Y EL VEREDICTO ENTERO, Y LA
PROPIA FILA CONTABA CUATRO.**

`verificar-despliegue.sh` salía con `exit 2` en «reglas de alerta» cuando no podía leer las reglas
cargadas de Prometheus. El veredicto era el correcto —«no vi» no es «está bien»— pero el `exit`
estaba de más. **Medido el 2026-09-15 con el puerto de Prometheus cerrado, antes de tocar nada: el
informe entero eran 32 líneas y terminaba en el título de esa sección.** Quedaban sin correr
`scrapes`, `alertmanager`, `versión`, **`el watchdog externo`** y `guiones derivados` —**cinco, no
las cuatro que decía esta fila**: omitía el watchdog— y, lo que la fila tampoco nombraba, **el
bloque del veredicto no se imprimía nunca**: la corrida salía 2 sin una sola línea que dijera por
qué. Después: **61 líneas, las diez secciones y las dos líneas de veredicto.**

**EL CÓDIGO DE SALIDA NO CAMBIÓ, y es lo que hace barato el arreglo.** `dudoso` prende
`SIN_VERIFICAR`, que el bloque final ya traducía a la misma salida 2. No se bajó ningún listón: se
dejó de confundir «esta comparación no se puede hacer» con «esta corrida se terminó». Es además el
idioma que el propio guion ya usaba para esa misma variable unas líneas más arriba, en las recording
rules del SLA.

**LO QUE APARECIÓ AL ABRIR EL CORTE — DOS DEFECTOS MÁS, LOS DOS DE LA FAMILIA DE SIEMPRE.** Era
previsible: ahí abajo ya se habían escondido cuatro de los cinco `$VAR` pegados a un carácter
no-ASCII que mataban el guion en el bash 3.2 de macOS.

1. **`scrapes` declaraba divergencias sobre cero información.** Con Prometheus mudo la lista de
   targets quedaba vacía y el bucle acusaba en ROJO a cada job del repo de «no estar en
   Prometheus» — tres rojos medidos, y eran los que prendían `producción diverge del repo` en el
   veredicto. `PROM_VIVO` ya se consultaba en las **otras cinco** secciones que dependen de
   Prometheus; ésta era la sexta y la única que no preguntaba: la guarda estaba en cinco de seis
   caminos. «alertmanager» tenía la misma forma con su propio servicio, y ahora la resuelve
   `AM_VIVO`. Los dos pasan a `dudoso`, que dice cuántos quedaron sin mirar y por qué.
2. **Un volcado de Python crudo en medio del informe.** De dos invocaciones de `python3` hermanas,
   la de `JOBS_VIVOS` no silenciaba stderr y la de `AM_CFG` sí: cuando la respuesta no era el JSON
   esperado se imprimían diez líneas de traceback entre el título de la sección y sus veredictos.

**LAS CUATRO GUARDAS NO ENUMERAN SECCIONES** (`internal/mcp/despliegue_informe_entero_test.go`), y
ésa era la condición para que esto no vuelva: la última sección se **deriva** del guion, la
prohibición de salir se busca entre dos anclas de **código** —el primer `titulo` y la primera
lectura de `$DIVERGE`—, y las otras dos preguntan por una propiedad y no por un inventario. Los
cuatro sabotajes se corrieron y cada uno cae en su propia aserción.

**Y UNO DE LOS CUATRO SABOTAJES SALIÓ INERTE EN EL PRIMER INTENTO, lo que vale anotar.** Apagar
`PROM_VIVO` dejaba la guarda en VERDE, porque al arreglar `scrapes` le quedaron DOS compuertas
—«¿contestó?» y «¿vino vacía la lista?»— y sacar una sola sigue terminando en `dudoso`. Se declaró
entonces el que sí muerde (la mitad de Alertmanager, que tiene una sola), y queda escrito adentro
de la prueba: quien quiera sabotear la mitad de Prometheus tiene que apagar las dos.

**2026-09-11 · A125 CERRADO — LA DECISIÓN DE ALCANCE SE TOMÓ: UN REGISTRO POR TRACK.**

La fila nombraba siete cabos —`specs/riel-local/tasks.md` (3) y
`specs/profundidad-derivada-del-diff/tasks.md` (4)— que no estaban acá ni en un registro propio,
o sea exactamente lo que la primera línea de este archivo prohíbe: algo abierto sin dueño. No los
adoptaba: los contaba, para que la decisión se tomara sobre algo medido.

**gio decidió: cada track lleva su `ABIERTO.md`.** Se descartó el archivo único para todo el repo,
y el motivo queda escrito porque es lo que nadie vuelve a anotar: éste ya pasa las 3900 líneas, y
sumarle los tracks vecinos lo vuelve ilegible — que es otra forma de que un cabo se pierda, sólo
que más difícil de ver que la anterior.

Lo que existe ahora: `specs/riel-local/ABIERTO.md` con `RL1`–`RL3` y
`specs/profundidad-derivada-del-diff/ABIERTO.md` con `PD1`–`PD4`. **Los números llevan prefijo del
track**, porque con tres registros en el repo un «A1» suelto no diría de cuál archivo es.

**Y LA GUARDA CAMBIÓ DE FORMA, que es la mitad que importa.** Antes tenía un TECHO —«no más de dos
carpetas sin registro»— porque la pregunta estaba pendiente y lo único que podía hacer era avisar
si se acumulaban. Con la decisión tomada, `TestLosCabosDeLasCarpetasVecinasEstanContados` le pide
a CADA carpeta con cabos declarados lo mismo: su propio `ABIERTO.md`, **con al menos tantas filas
como cabos declara**. Un archivo vacío no alcanza: tiene que NOMBRARLOS. Así una carpeta nueva
entra al barrido sola, sin que nadie suba un número — la guarda pregunta UNA cosa en vez de N.

Sabotajes: borrar `specs/riel-local/ABIERTO.md` → ROJO; dejarlo con 2 filas contra 3 cabos → ROJO,
nombrando las dos cantidades. Control tras restaurar, verde.


**2026-09-11 · DOS NÚMEROS QUE SE EVAPORARON: A74 Y A84.**

Salieron de la tabla 1 y NUNCA se les escribió la entrada de cierre, así que quedaron fuera del
registro entero: ni vivos, ni cerrados, ni declarados sin usar. Los dos siguen CITADOS desde el
código —`rotacion.go`, `methods_rotacion.go`, `rotacion_test.go` y `registry.go`— o sea que la
regla 6 («citalo para poder seguir la pista») apuntaba a la nada. Se reconstruyeron de `git log -S`
sobre este archivo, y los dos están efectivamente cerrados:

- **A74 — la contraseña de una sesión de pantalla quedaba EN CLARO en la base.** Tenía que llegar
  a la máquina de alguna forma, y el camino era el `argv` de `musubi:pantalla`, que
  `device_commands` guardaba tal cual: un volcado de la base era un llavero. **CERRADO**: hoy el
  secreto vive en un mapa en memoria del cerebro y la base guarda sólo su HASH. Lo dice
  `internal/mcp/rotacion.go` y lo ejercita `rotacion_test.go`; `methods_rotacion.go` aplica la
  misma regla a la rotación de tokens («misma regla que A74»).
- **A84 — una sesión de pantalla se llevaba puesta la contraseña permanente de RustDesk del
  dueño.** RustDesk tiene UNA sola ranura de contraseña permanente y `musubi_fleet_screen` la
  usaba de borrador. **CERRADO DECLARÁNDOLO, que es una forma legítima de cerrar y conviene que
  quede escrita**: no se puede restituir lo que RustDesk no devuelve, así que la herramienta AVISA
  antes de abrir la sesión — `registry.go` dice «Musubi NO la guarda ni la puede restituir hoy
  (A84). En una máquina ajena, decilo antes de abrir la sesión». El costo está dicho en el lugar
  donde alguien lo va a leer antes de pagarlo.

**Y LO QUE ESTO DEJÓ INSTALADO.** El piso de filas de cada tabla era un número TIPEADO —20 y 15
contra 29 y 21 reales— así que el modo de falla que decía cubrir («alguien vació la tabla») pasaba
con medio archivo borrado. Se reemplazó por la propiedad que sí es derivable y no envejece:
**ningún número del rango en uso puede desaparecer**. Cada uno tiene que estar vivo en una tabla,
nombrado en esta sección, o declarado nunca-usado. Lo custodia
`TestNingunNumeroDelRegistroSeEvapora`, y así se encontraron estos dos.


**2026-09-10 (segunda pasada) · LAS GUARDAS DEL DÍA ANTERIOR SE EVADÍAN CON UN ESPACIO. Once
sabotajes en verde, y el peor era cosmético.**

El arreglo de la mañana estaba bien; las guardas que lo sostenían estaban ancladas en la **forma
literal** del bug viejo. Un barrido adversario las evadió once veces, y esto es lo que quedó cerrado:

- **UN ESPACIO.** Este archivo entero como estaba en `f9be15a` —las mismas 22 filas cerradas adentro
  de la tabla 1, byte por byte— con **un espacio de padding de alineación de más** en la columna del
  número pasaba en VERDE: los dos reconocedores de fila exigían exactamente un espacio detrás de la
  barra. Ya no se adivina la forma de una tabla: se **parsea** —partir por la barra respetando `\|`,
  limpiar la celda, trabajar con celdas—, y la columna que decide se pide **por su nombre**
  (`Slice`, `Por qué no`), nunca «la última».
- **EL VEREDICTO EN LA SEGUNDA ORACIÓN.** La guarda cortaba en el primer punto, así que 18 de las 22
  filas escapaban escribiendo «falta el redespliegue. Por lo demás quedó cerrado» — que es A99/A102
  con las cláusulas dadas vuelta.
- **EL VOCABULARIO.** Reconocía tres palabras sacadas de las 22 celdas que ya estaban; «hecho»,
  «resuelto», «completado», «listo» y «ya salió» pasaban. **Una lista de palabras malas siempre le
  falta la próxima**, así que la pregunta se dio vuelta: la columna que decide tiene que **empezar
  con una de las cuatro formas de asignación** que este registro usa (un slice, `sin asignar`,
  `gio`, `acción del operador`). Es una lista de formas BUENAS: una palabra de cierre nueva falla en
  vez de pasar.
- **Y EL FALSO POSITIVO DE A31 SE ARREGLÓ MIRANDO DONDE DECIDE, NO CON UNA EXCEPCIÓN.** «`VerificarFirma`
  **falla cerrado**» estaba en la celda de `Slice` porque esa celda arrastraba **4880 caracteres** de
  medición: cincuenta veces la siguiente más larga. La prosa se plegó a «Por qué no está», que es su
  columna, y ahora hay un **tope de largo** para la que decide. Por eso se puede revisar la celda
  entera —todas sus oraciones— sin una sola excepción.
- **LA TABLA 2 NO TENÍA NINGUNA GUARDA**, y se habían declarado deliberadas las dos ausencias. Se
  re-decidieron: `TestNingunaFilaDeLaTabla2EsUnCementerio` cubre a la vez la hermana de la regla 1
  (una decisión que se declara cerrada) y la **regla 3** («cada línea dice bajo qué condición se
  revisa»), que **seis de veintiuna filas no cumplían** —B3, B5, B6, B13, B20 y, con otra redacción,
  B2 y B4—. Las siete la dicen ahora.
- **EL BARRIDO DE SPECS TENÍA CUATRO AGUJEROS, Y TRES ERAN DE UNA LÍNEA.** El piso era GLOBAL, así
  que renombrar `## 2 · Lo que queda fuera` a `## Fuera de alcance` en un `spec.md` dejaba una
  sección entera invisible y la prueba pasaba con 14 secciones y 45 ítems (de 15 y 47): ahora el
  piso es **por archivo** y además un título que hable de lo que queda afuera y no se reconozca se
  denuncia como renombre. El glob **no recursaba**, así que un `spec.md` en un subdirectorio del
  track era invisible: ahora se camina el árbol. `tieneCasa` daba por registrado un ítem por las
  palabras «despliegue», «por diseño», «Cero dependencias» y `HECH` **como substring**, que son
  prosa corriente en estos specs: cada marca está anclada ahora en la forma que decide (HECHO y
  DESCARTADO tienen que decir **en qué slice**). Y sólo se reconocía la viñeta `- **`: el asterisco,
  el ítem sin negrita y el indentado **ni siquiera sumaban al contador**, así que el piso tampoco los
  veía. Con las cuatro cosas arregladas el barrido pasó de 47 a **66 ítems**, y los diecinueve que
  aparecieron destaparon **tres cabos reales sin número** en
  `specs/flota-shell-contra-sshd-real/tasks.md`, que son **B18**, **B14** y **B15** y ahora lo dicen.
- **LOS NÚMEROS DE ESQUEMA Y LOS NOMBRES DE PRUEBA NO SE CRUZABAN CON NADA**, y así se pudrieron
  A99, A102 y A116. `TestElRegistroNoCitaEsquemasNiPruebasQueNoExisten` cruza cada esquema citado
  contra `internal/memory/migrations.go` —leyendo el campo `version:` y no un comentario— y cada
  `TestXxx` citado contra el árbol; y la columna que decide de la tabla 1 no puede mandar a
  desplegar a un esquema que no sea el más alto del repo, que es el defecto de A116 exacto.
  La única cita fantasma que queda es la de la historia de `TestElTokenNuevoSePersisteAntesDeEstrenarse`,
  y se acepta porque su párrafo **dice que no existe**: la excepción no es una lista de nombres.

**2026-09-10 · EL REGISTRO DECÍA COSAS FALSAS SOBRE SÍ MISMO, Y NINGUNA DE LAS CINCO GUARDAS QUE LO
CUSTODIAN PODÍA VERLO. Tercera auditoría del propio archivo.**

**El defecto de fondo no es ninguna de las filas: es que la regla 1 no tenía guarda.** La regla dice
«al cerrar un slice, **borrar** su línea de la tabla 1». Se cumplió a mano hasta que dejó de
cumplirse, y como nadie la comprobaba, **veintiuna de las cuarenta y ocho filas de la tabla 1
declaraban en su propia celda de estado que el cabo ya estaba cerrado**. La tabla que existe para
contestar «¿qué falta?» contestaba con un 44 % de ruido, y peor: quien contara las filas para
saber cuánto queda contaba mal por casi el doble. Ahora la custodia
`TestNingunaFilaDeLaTabla1SeDeclaraCerrada`, y **no pregunta por la palabra suelta** — un grep de
«cerrado» sobre la celda da un falso positivo real que estuvo puesto todo el tiempo: **A31** dice
«`VerificarFirma` **falla cerrado**», que es el modo de fallo de una verificación de firma y no el
estado de un cabo. La guarda mira la **cabeza del veredicto** de la columna que decide.

**LAS TRES CORRECCIONES QUE NO SON DE FORMA, y las tres se midieron contra el código, no contra un
informe:**

**(1) A116 mandaba desplegar «el cerebro a esquema 48» y el repo está en 53.** Las migraciones
49…53 entraron después de la última edición de este registro, en el mismo PR (#426) que cerró
A115/A116/A120, y nada acá lo custodiaba. Y no era sólo un número viejo: **la 48 de hoy es otra
cosa** (`schema_read_floor`), mientras la columna que A116 necesita —`devices.servicios_omitidos`—
vive en la **51**. Un objetivo de despliegue obsoleto que además señala otra migración falla en la
dirección tranquilizadora: una base parada en 48 tiene ese número y no tiene la columna. Lo mismo
con A99 y A102, que decían «migración 47»: hoy la 47 es `panel_con_modelo_y_evidencia` y las dos
columnas que ellos esperan (`motivo_no_preguntar`, `token_fuente`) están en la **50**, porque la
**52** tuvo que reparar una bifurcación entre main y flota.

**(2) A99 y A102 estaban ABIERTOS escondidos detrás de la palabra «cerrado».** Sus celdas decían
«✔ cerrado; falta el redespliegue», que es una contradicción en cuatro palabras: si falta el
redespliegue, la columna no existe en la base y el cabo está vivo. Un barrido que filtre las filas
SIN «cerrado» no los ve, y el que filtre las que LO tienen los borra. Ahora su estado dice lo único
que decide: **falta el redespliegue del cerebro**, contra el esquema 53.

**(3) A92 tenía una celda de estado INVISIBLE que decía lo contrario de la visible.** En el cuerpo
había un `\| **gio** ✔ cerrado; queda consolidar a un solo agente \|` con las barras **escapadas**:
Markdown no lo dibuja como celda, así que el registro mostraba `— (cerrado)` mientras el texto de
al lado admitía un pendiente que nadie veía. Es el defecto de **B20** y **A112** por tercera vez
—una celda que existe en el archivo y no existe para quien lo lee—, y esta vez lo que se comió no
fue una palabra sino un cabo abierto. **A92 se queda en la tabla 1.**

**LA REGLA 4 ERA FALSA, y su falsedad tenía la forma que este archivo persigue: señalaba afuera
mientras el agujero estaba adentro.** Decía que `specs/riel-local/` «es EL que hoy tiene ítems vivos
sin registro propio». Medido: los tres ítems de `specs/riel-local/tasks.md` declaran su razón en el
lugar (uno dice «despachado»), y en cambio **el propio track de flota tenía OCHO ítems fuera de
alcance que ninguna guarda miraba** —tres en `specs/flota-alertas-y-politicas/spec.md` y cinco en
`specs/flota-shell-interactiva/spec.md`—, invisibles por dos agujeros que se tapaban entre sí en
`TestNingunCaboDeFlotaSeQuedaSinRegistro`: el glob miraba sólo `tasks.md`, y el regex del
encabezado rechazaba `## 2 · Lo que queda fuera` por el número y el punto medio. **Cualquiera de
los dos arreglado por separado habría dejado la mitad del agujero**, y por eso ninguna auditoría
anterior lo notó: las dos secciones fallaban por las dos razones a la vez. Uno de esos ocho
—«Cooldown persistente. Vive en memoria»— **declaraba faltante algo que A24 cerró con la migración
33** y que `TestElCooldownSobreviveUnReinicioDelCerebro` ejercita en verde: un spec mintiendo sobre
lo que falta, que es exactamente el daño que la guarda existe para impedir.

**Y una cita a código inexistente, la tercera de la serie de `cerrarSesionesColgadas`:** A109 y
`internal/config/secreto_env_test.go` nombraban `TestElTokenNuevoSePersisteAntesDeEstrenarse` como
la guarda del orden del archivo de tokens. **Esa función no existe en el repo.** La que sí lo fija
es `TestElAgenteGuardaElTokenNuevoYLoEstrena` (`cmd/musubi/agent_token_test.go`), y su aserción es
literalmente `se esperaba [viejo nuevo]`. Un doc que nombra código inexistente hace que nadie vaya
a mirar lo que sí hay.

**Se abre A123** con lo que quedaba sin número al cerrar A120: los **346 sabotajes declarados sin
veredicto**.

**LO QUE CAMBIÓ EN LAS GUARDAS.** `TestNingunCaboDeFlotaSeQuedaSinRegistro` barre ahora **todos los
`.md` del track**, no sólo `tasks.md`, acepta encabezados numerados, y **cuenta las secciones que
encontró contra un piso**: si el reconocedor se rompe, la prueba falla en vez de pasar vacía —cero
secciones tiene que significar «el barrido se rompió», nunca «no había nada que mirar».
`TestElRegistroDeAbiertosSigueEnPie` dejó de ser cuatro `strings.Contains` que pasaban con la tabla
reducida a una sola fila: ahora parsea las tablas por dentro y exige encabezados, pisos de filas y
celdas de estado no vacías. Y se suma `TestNingunaFilaDeLaTabla1SeDeclaraCerrada`, con su control
positivo y su falso positivo conocido clavados los dos.

**Las veinte filas que bajan de la tabla 1 van enteras acá abajo**, con el texto que tenían, para
que cerrar un cabo no cueste tener que ir a buscar al historial de git por qué se cerró.

**A88 CERRADO (2026-09-05) — El candado anti fuerza-bruta es por IP, así que un vecino con la credencial vieja deja afuera a la persona — y el cerebro no sabe decir quién falló**

`newAuthLimiter(5, time.Minute)` (`internal/mcp/http.go:139`) bloquea **por IP**: cinco 401 y sesenta segundos de 429 **antes de mirar el token** (`:160`); un auth bueno resetea el contador (`:184`). **Medido el 2026-09-05, rotando el token de `davantis`.** A las 00:54 —minutos de la revocación— `musubi_http_requests_total{result="unauthorized"}` arrancó a subir y no paró: 0 → 185 en una hora, entre +1 y +7 por minuto; el contador se reinició a las 01:50:18 con el reinicio de `musubi-brain.service` y siguió subiendo igual. El origen es **un `musubi daemon`** —el servidor MCP stdio de OTRA sesión de Claude Code en la misma máquina— con el token revocado **en su entorno**: un proceso lee `os.Getenv` de su copia, fijada en el `exec`, así que arreglar el archivo y el `.bashrc` no le llega nunca. **Y matarlo no alcanza**: Claude Code lo revive desde el proceso de la sesión (arrancado ANTES de la rotación), y el hijo nuevo hereda la misma credencial muerta — verificado por `sha256` del valor en `/proc/<pid>/environ`: el daemon 42142 se mató a las 01:49 y el 308056 nació a las 01:59:18 con el mismo token viejo. **El daño no lo paga el que golpea, lo paga el vecino**: gio pasó una hora comiendo 429 con una credencial válida, porque comparte IP con el ruidoso. Y el ritmo real oscilaba entre 1 y 7 por minuto contra un umbral de 5, así que la puerta se abría y se cerraba sola — lo que desde afuera se lee como mala suerte de timing y manda a diagnosticar cualquier otra cosa. **La segunda mitad del cabo es la que más duele**: el cerebro **no registra los 401 en el journal** y la métrica no lleva etiqueta de IP ni de principal, así que a la pregunta «¿quién está fallando?» el sistema no puede contestar. Hubo que muestrear `ss` en las dos puntas para nombrar al culpable. Sin atribución, una tormenta de auth es indiagnosticable desde adentro. Las dos salidas son decisiones, no obviedades: (a) que el candado no cuente sólo por IP —o que un principal válido desde esa IP compre una gracia—, y (b) etiquetar el rechazo con algo atribuible sin volverlo un registro de secretos. **2026-09-05 — CERRADO, las dos mitades.** (a) El candado se mira AHORA DESPUÉS de resolver el token (`internal/mcp/http.go`), así que una credencial válida no paga nunca por el vecino. No le regala nada a quien prueba: `resolve()` es un hash y una comparación en tiempo constante, sin I/O ni escrituras, y el que falla sigue viendo 429 al agotar sus intentos — un 429 no distingue «token equivocado» de «IP castigada», así que tampoco aprende nada. **El mismo arreglo va en `deviceDeRequest`** (`shell_agente_http.go`), donde el orden original tenía mejor razón —`DevicePorToken` consulta la base y el candado ahorraba esa consulta— pero el daño era peor: dejaba afuera al AGENTE de una máquina de la flota con su token de device válido, y la sesión de shell se caía sola sin decir por qué. Un SELECT por índice cuesta microsegundos; que un agente legítimo no entre cuesta una sesión. (b) La atribución existe: `internal/mcp/authlog.go` escribe una línea WARN con `ip`, `motivo` y `ruta`, **una por IP por minuto**, y esa línea dice **cuántas se callaron** —el freno no puede esconder el volumen, que es justo el dato que separa «un cliente roto» de «una tormenta»—, con techo en el mapa para que rotar IPs de origen no haga crecer la memoria sin límite. La atribución va al LOG y no a una etiqueta de la métrica: una serie por IP es cardinalidad sin techo, y encima la escribiría el atacante. En `/metrics` quedan dos contadores acotados: `musubi_auth_failures_total{motivo}` —`sin_credencial` vs `credencial_desconocida`, que son dos mundos distintos, uno es un cliente propio mal configurado y el otro es alguien probando— y `musubi_auth_lockouts_total`. Con esa sola etiqueta el diagnóstico de hoy habría durado segundos: habría dicho `sin_credencial` y nombrado la IP. Seis pruebas nuevas en `auth_candado_test.go`, incluida la que falla si alguien mueve el candado de vuelta arriba. **VERIFICADO EN PRODUCCIÓN** el mismo día, contra el cerebro real tras desplegar `0acf11a`: cinco intentos con un token falso desde `100.114.63.7` dieron 401, 401, 401, 401 y **429** —el quinto castiga, como dice el código— y acto seguido la credencial VÁLIDA desde esa misma IP castigada contestó **200**. Esta mañana esa última llamada era un 429 y tuvo a gio afuera siete horas. La atribución también quedó medida: el journal escribió **una sola línea** para los cinco fallos —`ip=100.114.63.7 motivo=credencial_desconocida ruta=/mcp agente=curl/8.5.0`—, o sea que el freno por IP funciona sin esconder nada, y los contadores marcaron `musubi_auth_failures_total{motivo="credencial_desconocida"} 5` y `musubi_auth_lockouts_total 1`.

**A89 CERRADO (2026-09-05) — `MUSUBI_TOKEN_FILE` está documentado como «lo recomendado» y NINGÚN `.go` lo lee: seguir el consejo desarma el daemon y abre una tormenta silenciosa de 401**

`deploy/musubi-tool.sh:21` dice textual «`MUSUBI_TOKEN_FILE=/ruta` un archivo modo 600 con el valor **(recomendado)**», y `:38` explica que `MUSUBI_TOKEN` le gana. Pero eso vale **sólo para los scripts de shell**: `grep -rn MUSUBI_TOKEN_FILE --include=*.go` devuelve **cero**. El binario lee la env var que nombra `sync.auth_token_env` con `os.Getenv`, y nada más. **Medido el 2026-09-05**: siguiendo la recomendación se cambió `export MUSUBI_TOKEN=…` por `export MUSUBI_TOKEN_FILE=…` en el `~/.bashrc`; los scripts siguieron andando —así que la señal era «arreglado»— y el `musubi daemon` quedó **sin credencial alguna**, fallando su drain cada 30 s contra el central. Resultado: `musubi_http_requests_total{result="unauthorized"}` subiendo ~2/min sin parar, el candado por IP (A88) mordiendo a la persona, y el `dead-letter` del outbox creciendo (7 → 10 en una hora) con `sent` congelado en 2034 — observaciones descartadas de a una, cada una anotando el mismo 401 en `last_error` que nadie mira. **Y hay una segunda trampa que costó tres hipótesis equivocadas**: el daemon corre con `cwd` en el repo, así que NO usa `~/.musubi/config.yaml` (donde `sync.enabled` es **false**) sino `<repo>/.musubi/config.yaml` (donde es **true**, con `central_url` y `auth_token_env: MUSUBI_TOKEN`). Leer el config del home y concluir «el sync está apagado, no pueden ser ellos» descarta la causa correcta con evidencia que parece dura — es la misma familia que las dos `memory.db`. Las salidas: (a) que el binario lea `*_FILE` como hacen los scripts —el patrón `_FILE` es estándar y el arreglo es de diez líneas—, o (b) que la documentación deje de recomendar lo que sólo la mitad del sistema entiende. Hoy la ayuda del propio repo lleva al usuario a romperse. **2026-09-05 — CERRADO por la salida (a), que era la barata.** `internal/config/SecretoDeEnv(nombre)` resuelve la variable directa o el archivo `<VAR>_FILE` —con la misma precedencia que `musubi-tool.sh`, y con `TrimSpace`, porque un archivo escrito con `echo` termina en salto de línea y ese salto viaja adentro del bearer y produce un 401 que no dice por qué—. Devuelve **error** si el archivo fue nombrado y no se pudo leer: una configuración rota merece ruido, no un secreto vacío que reaparece como un 401 sin causa. Lo usan `NewSyncClient` y `nuevoEmpujadorOTLP`, y **los dos fallan cerrado** si `auth_token_env` está declarado y no resuelve a nada. **El hallazgo lateral vale tanto como el arreglo**: `fleet_otlp.go:301` YA tenía esa regla escrita palabra por palabra —«un auth_token_env declarado que apunta a una variable VACÍA: el empuje sale sin credencial y el destino responde 401 para siempre, con la configuración puesta»— y su hermano `NewSyncClient` no la tenía. La lección estaba aprendida de un lado y no se aplicó del otro: es el mismo patrón que este archivo persigue, una fila adentro del código. Nueve pruebas nuevas entre `secreto_env_test.go` y `syncclient_credencial_test.go`.

**A91 CERRADO (2026-09-05) — El auto-heal no pasa por el eje de consentimiento: `prohibido` no lo detiene y `avisa` no avisa — y con eso el costo declarado de A86 es falso en cinco superficies**

`ConsentimientoEfectivo()` tiene **ocho llamadores y ninguno está en `politicas.go` ni en `scheduler_flota.go`** (`methods_shell.go` ×3, `methods_pantalla.go` ×4, `methods_exec.go`, más el de lectura en `methods_fleet.go`). Del lado de la máquina tampoco hay red: `cmd/musubi/agent.go` y `avisador.go` no mencionan consentimiento — el agente corre lo que hay en la cola. **Medido el 2026-09-05 corriendo el barrido real `aplicarPoliticas`** con el grado del device fijado y `puede_preguntar = true` en los tres casos: `avisa` → 1 comando encolado, `pide` → 1 comando encolado, `prohibido` → **1 comando encolado**. Y en la fila `avisa` el único comando es el `journalctl`: **no hay ningún `musubi:avisar`**. Las guardas de `actuarSiCorresponde` son cuatro —ventana de mantenimiento, cooldown, principal existe, `PuedeSobreDevice(…CapExec)`, `argvPermitido`— y su propio comentario dice «**LAS DOS COMPUERTAS, LAS MISMAS QUE PARA UNA PERSONA**»: son dos, y una persona ahora pasa TRES. El camino está vivo: `select origen, count(*) from device_commands` da `politica` = 7, todos de `auto-heal` sobre `musubi-server` con exit 0, y ese principal ya tiene `fleet.exec: ['*']`, así que lo único que hoy limita el alcance es la lista `devices` de la política. **`prohibido` está descrito en todas las superficies como el candado del dueño, que «no se abre NUNCA, aunque la capacidad esté perfectamente concedida»**: cierra los tres caminos con una persona detrás y no cierra el exec cuando la orden la dispara un temporizador. **La segunda mitad es epistémica y toca una decisión ya tomada.** El costo de A86 está escrito con estas palabras en CINCO lugares —`registry.go:1386` y su golden, `Threat_Model.md:196`, `ABIERTO.md:767`, el comentario de `methods_exec.go` y el de la celda `exec/pide` en `consentimiento_matriz_test.go`—: «una máquina en `pide` NO recibe auto-heal por exec». **Sí lo recibe.** Y el argumento con el que se eligió endurecer —«los dos errores no cuestan igual: bloquear de más SE NOTA, el auto-heal deja de actuar y alguien lo ve»— no tiene con qué cumplirse: el auto-heal no deja de actuar, y **no existe ninguna métrica ni alerta de un rechazo por consentimiento** (el grupo `musubi-politicas` tiene once reglas y ninguna lo nombra; el camino sólo emite `musubi_fleet_policy_actions_total`). Los dos filos son operativos al revés de lo temido: quien ponga `pide` creyendo que corta la automatización **no la corta**, y quien lea la doc va a bajar una máquina a `avisa` «para no perder el auto-heal», aflojando el eje por un costo que no existe. La decisión puede seguir siendo la correcta; la premisa no era cierta, y conviene saberlo antes de que alguien la cite como precedente. **No lo introdujo A86** —es anterior— pero A86 lo vuelve incoherente: endurece al humano y deja intacto al robot. **2026-09-05 — CERRADO. Decisión de gio: EL EJE GOBIERNA AL AUTO-HEAL.** `actuarSiCorresponde` tiene ahora una TERCERA compuerta —su comentario decía «las dos compuertas, las mismas que para una persona» mientras una persona ya pasaba tres—: `prohibido` frena, `pide` frena con el mismo criterio de A86 (un barrido por temporizador no tiene dónde esperar un sí, y a diferencia de un `exec` a mano no hay nadie que pueda reintentar), y `avisa` actúa **encolando el aviso**. El aviso REUSA `encolarAvisoDeAcceso`, que es todo el punto de A83: escribir una cuarta copia del bloque habría dejado la causa intacta para el quinto camino. **Y el costo declarado de A86 pasó de falso a verdadero sin que nadie tocara esos cinco textos** — hoy una máquina en `pide` de verdad no recibe auto-heal—, lo que se dejó anotado en la celda `exec/pide` de la matriz porque un texto que se vuelve cierto solo es donde más fácil se vuelve a mentir. **LA OTRA MITAD, que era la premisa de la decisión, también se cerró**: el argumento «bloquear de más SE NOTA» no tenía mecanismo, y ahora `musubi_fleet_policy_actions_total{result=~"consentimiento_.*"}` cuenta `prohibido` y `pide` SEPARADOS —el segundo mide exactamente cuánto se ganaría implementando la pregunta por política, que es la puerta que queda abierta y está dicha— con la alerta `PoliticaFrenadaPorConsentimiento` en `info` y `for: 6h`, porque una política frenada es un estado y no un evento. **La guarda que impide el QUINTO camino es lo que más vale**: no cuenta caminos sino que exige, por AST, que todo archivo que llame a `EncolarComando` llame también a `ConsentimientoEfectivo` — las dos veces que esto pasó (A83 con la shell, A91 con el auto-heal) el camino nuevo llegó en un archivo NUEVO. Su primera versión miraba el TEXTO y un comentario la dejaba en verde con el defecto puesto; lo destapó correr el sabotaje, y quedó escrito adentro. Cuatro sabotajes verificados en rojo, incluido preguntar por `avisa` antes que por `pide`, que reproduce el defecto original de A83/A85.

**A93 CERRADO (2026-09-05) — Las 11 reglas del SLA no las instala ningún guion ni las vigila ninguna alerta — y son las únicas de las tres familias sin red cruzada**

`deploy/musubi-recording.yml` (grupo `musubi-sla`, 11 reglas) **no lo copia nadie**: `deploy/docker/preparar.sh` instala `musubi-alerts.yml`, `musubi-alerts-backup-offhost.yml` y `musubi-alerts-flota.yml` y ninguna más; `install-musubi-prometheus.sh` sólo la primera; `grep -rn musubi-recording deploy/ --include=*.sh --include=*.yml` no devuelve nada fuera del encabezado del propio archivo; y `redesplegar-cerebro.sh` no menciona reglas. **Ninguna alerta las cuenta**: de las 55 reglas cargadas, las dos que usan `prometheus_rule_group_rules` son `ReglasDelCerebroSinDesplegar` (`!= 20`) y `ReglasDeFlotaSinDesplegar` (`!= 24`) — es decir, las otras dos familias **se vigilan cruzadas a propósito, cada una desde el archivo de la otra, exactamente contra este modo de falla**, y el SLA quedó afuera del patrón. Mientras tanto `prometheus_rule_group_rules{...musubi-recording.yml;musubi-sla}` = 11. **Que se instalan a mano se ve en las edades**: `count_over_time(musubi:device_up:norm[30d])` da 143 muestras (11,9 h) y `count_over_time(musubi:service_up:cobertura30d[30d])` da 75 (6,25 h) — **tres momentos de instalación distintos, ninguno el del despliegue**. Y este despliegue es justo el que cambió el archivo (`git diff a243281..b97a81c -- deploy/` da `musubi-recording.yml` con 60 líneas agregadas, por `bb80781` y `4cf9641`). Hoy no hay daño: las 11 expresiones vivas son idénticas al repo, verificado una por una. **El riesgo es el próximo despliegue**: si nadie lo copia, las reglas se quedan viejas o desaparecen, los `avg30d` siguen dando un número plausible, y las dos guardas que existen siguen en `inactive` porque cuentan otros dos archivos. **Segundo problema del mismo archivo, independiente**: publica «92 %» y «69 %» rotulados **a 30 días** calculados sobre el **1,65 % de la ventana** —11,9 h de historia—, y la cobertura que se agregó justamente para poder decirlo no la lee ninguna alerta. Un SLA que se le firma a un cliente no puede ser lo único sin red. **2026-09-05 — LA MITAD DEL DESPLIEGUE, CERRADA (`35b26f2`).** `preparar.sh` ahora lo instala atado a las reglas de flota (van juntas o ninguna: sus once reglas derivan de `musubi_fleet_*` y su guarda vive dentro del archivo de flota); `ReglasDelSlaSinDesplegar` lo cuenta desde `musubi-alerts-flota.yml`, con el conteo custodiado por `TestCadaArchivoDeReglasCustodiaElConteoDelOtro` para que no se pudra; `verificar-despliegue.sh` dejó de ser ciego —filtraba `type == "alerting"` y globeaba `musubi-alerts*.yml`— y ahora distingue las cuatro respuestas en vez de dos, para lo cual el archivo declara por fin su `# despliegue: condicional`; y `verificar-cobertura.sh`, que tenía el mismo defecto un nivel arriba (su lista de ARCHIVOS era a mano, con el argumento contra las listas a mano escrito al lado), destapó una métrica que nadie verificaba: `musubi_fleet_service_declared`. Más la sección del RUNBOOK, cuya falta la denunció el propio `TestCadaRunbookDeUnaAlertaApuntaAUnaSeccionQueExiste`. Tres sabotajes verificados. **LO QUE SIGUE ABIERTO ES LA OTRA MITAD Y ES UNA DECISIÓN**: los `avg30d` se publican rotulados «a 30 días» calculados sobre el 1,65 % de la ventana, y `musubi:service_up:cobertura30d` —la serie que existe justamente para poder decirlo— no la lee ninguna alerta. Las salidas no son equivalentes: (a) alertar cuando la cobertura baja de un umbral, (b) que el número se publique con su cobertura al lado y no desnudo, o (c) no publicar un «30 d» hasta tener 30 d. **2026-09-05 — CERRADO TAMBIÉN ESTO. gio lo dejó a criterio, y lo que se hizo no fue ninguna de las tres tal cual, porque medirlo cambió la pregunta.** Primero: **las cuatro series de `:cobertura30d` YA existían** —device, project, service y project_service— así que «publicar la cobertura al lado» no era el trabajo. El trabajo era que **alguien la consuma**, y no la consumía nada: ni una alerta, ni un panel, ni un guion. Y no hay consumidor del SLA en el repo todavía, así que el riesgo es FUTURO y el mecanismo tiene que sobrevivir a quien construya el reporte. **Ahí está el punto**: quien lo construya va a escribir `avg30d`, porque es el nombre que suena a lo que busca; un número al que hay que acordarse de pedirle su cobertura al lado se publica solo. Así que la defensibilidad viaja EN LA SERIE: **`musubi:*:sla30d`** —device, project y service— es el mismo promedio pero **existe únicamente si la cobertura llega a 0,95, y si no DESAPARECE**. Un panel dibuja un hueco, que es la verdad, en vez de un 92 % que no se sostiene. `avg30d` queda como diagnóstico y así está rotulado. **El umbral es 0,95 y el motivo está escrito**: con `interval: 5m`, 30 días son 8.640 muestras, así que el 5 % son 36 h sin medir — y un SLA de uptime se escribe contra 99,9 %, que son 43 minutos al mes, o sea que un mes con día y medio DESCONOCIDO no puede sostener una afirmación de ese orden. **Y NO SE PUSO LA ALERTA DE «cobertura baja», que era la opción (c), porque medirla la descartó**: no se puede apagar arreglando algo —la única salida es que pase el tiempo— y una alarma que no se apaga actuando es cómo se enseña a ignorar un canal, que este repo ya pagó con los trece `MaquinaCaida` de A79. Lo accionable es la CAÍDA: mientras el TSDB acumula historia la cobertura sólo sube, así que un `delta` negativo significa que algo se rompió —TSDB que perdió datos, scrape cortado, reglas recargadas con otra definición—, y eso lo vigila `CoberturaDelSlaSeCayo`. Tres guardas nuevas: que toda familia con promedio tenga su `:sla30d`, que ese `:sla30d` esté ACOTADO por la cobertura de su familia (un `:sla30d` que fuera copia del promedio es peor que no tenerlo, porque su nombre promete lo que no cumple), y que los tres umbrales sean el MISMO número — en YAML no hay constantes y tres números iguales escritos a mano es cómo uno se queda viejo. Tres sabotajes verificados; borrar un `:sla30d` pone en rojo tres guardas a la vez.

**A98 CERRADO (2026-09-05) — El actualizador de Windows elegía la instalación por «el primer proceso musubi que aparezca», y en una máquina con dos eligió la equivocada — pero lo grave es que el cambiador obedece a una tarea GLOBAL desde cualquier carpeta**

`deploy/actualizar-agente-windows.sh` resolvía la carpeta de instalación con `Get-Process musubi \| Select-Object -First 1`. En `davantis-1` conviven **doce** procesos `musubi.exe` en **dos** carpetas: tres del agente de flota en `AppData\Local\Musubi` y nueve de la app de escritorio en `AppData\Local\Programs\musubi` —cinco `daemon` y cuatro `cerebro`, la app corriendo su propio cerebro local—. **Medido el 2026-09-05**: el `-First 1` eligió la de la app, y la actualización entera fue ahí: bajó el binario, refrescó el cambiador y lo lanzó. El agente de flota nunca se tocó y siguió reportando la versión vieja, así que **el despliegue se veía fallido por el motivo equivocado**. **Lo que hace a este cabo peor que un bug de selección**: `cambiar-agente.cmd` deriva su carpeta de `%~dp0` —bien— pero su paso [1] para la tarea **por nombre global** (`Musubi Agente de Flota`, única por máquina). O sea que una copia del cambiador en CUALQUIER carpeta **para al agente real** y después cambia un binario que no es el suyo. Eso pasó: se detuvo el agente de verdad desde la carpeta de la app. Lo único que evitó el destrozo fue una casualidad —esa carpeta no tiene `device.token`, así que el paso [4] no pudo probar el binario nuevo y el rollback lo devolvió—. Una casualidad no es una defensa. **Y la cautela ya estaba escrita a dos archivos de distancia**: el propio `cambiar-agente.cmd` nombra explícitamente la carpeta de la app de escritorio para no matarla con un `taskkill /IM`. Sabía que había dos instalaciones, y el guion de al lado elegía a ciegas. Es la forma dominante de defecto de este código: entre esta sesión y musubi-00 se encontraron **diez casos en un día**, en subsistemas que no se tocan entre sí. La pregunta que rinde no es «¿esto está mal?» sino **«¿quién más hace esto, y tiene la misma cautela?»** — y su corolario práctico: **si el que lo hace bien lo dice en un comentario, el hermano que no lo hace está a un `grep` de distancia**. **2026-09-05 — ARREGLADO, con revisión adversaria de por medio.** (a) El guion elige por `device.token` —la credencial del dispositivo, el mismo archivo que usa el paso [4] del cambiador— y **se para ante 0 o ante 2**; además cada paso IMPRIME la carpeta elegida, que antes no se sabía hasta el paso 5, cuando ya había escrito dos archivos adentro. (b) `cambiar-agente.cmd` gana su propio candado: si su carpeta no tiene `device.token`, **no toca la tarea ni ningún binario** (`exit /b 5`). Es la defensa que faltaba, y va en el archivo que ejecuta la acción, no sólo en el que la decide. (c) De la revisión salieron cuatro defectos PREEXISTENTES que se arreglaron de paso: el extractor de la bitácora tiraba `stderr` y `error`, así que cualquier falla imprevista salía como un «exit=1» mudo —y el timeout del ejecutor, que escribe `error` y deja `exit_code` en None, salía como «exit=None» sin motivo—; la espera local estaba clavada en 180 s mientras el paso 3 pedía 300, así que el guion se rendía **con el comando todavía corriendo** y el `trap` le bajaba el servidor HTTP debajo a un `fetch` a medio bajar; el paso 5 pegaba la ruta dentro de una cadena sin comillas para `cmd`; y el recorte del mensaje a 200 caracteres cortaba justo donde estaba la segunda carpeta. **Los dos que quedaban abiertos se cerraron el mismo día.** (d) El guion tiene ahora sus guardas en `internal/mcp/despliegue_actualizador_agente_test.go`: **cinco pruebas, cada una con su sabotaje nombrado y verificado en rojo** — que no vuelva el `-First 1` (mirando línea por línea y salteando comentarios: la primera versión se disparaba con el comentario que explica el cabo, o sea que la documentación del arreglo rompía su propia guarda), que el resolver se pare ante 0 y ante 2, que el candado del cambiador esté **antes** del `schtasks /end` —el orden es la propiedad, no la presencia—, que el cambiador siga siendo ASCII puro, y que el guion no cante victoria sin confirmar. (e) **El verde final ya no lo da la versión sola**: cuando la fila reporta la versión nueva, el guion pide una confirmación EN LA MÁQUINA de que hay un proceso vivo corriendo desde la carpeta del agente, y si no lo hay falla diciendo que la versión la escribió el latido de prueba y que la tarea no arrancó. **Y la prueba se rompió a sí misma antes de servir, de la forma más instructiva posible**: el archivo se llamó primero `despliegue_agente_windows_test.go`, y Go lo IGNORÓ ENTERO — un archivo terminado en `_windows_test.go` lleva restricción de build implícita por GOOS y sólo compila en Windows. `go test` contestó `ok` y `go vet` pasó; las cuatro pruebas no existían. Es el defecto que este archivo custodia, una vuelta más adentro.

**A101 CERRADO (2026-09-05) — «¿Quién más hace esto?» sobre A89: eran SIETE lugares, no dos — y los dos que ya lo hacían bien discrepan entre sí sobre cuál gana**

A89 arregló `NewSyncClient` y `nuevoEmpujadorOTLP`. Aplicada la pregunta que rinde, el barrido dio **cinco más**, uno de ellos en el MISMO `internal/mcp/http.go` que se había tocado: `resolveServiceAuth` —el token del cerebro central—, `internal/provision/provision.go`, el canal `musubi cerebro`, el dashboard, la shell interactiva y `internal/cognition/factory.go`. Todos leían con `os.Getenv` a secas la variable NOMBRADA por un campo `auth_token_env`/`TokenEnv`, así que para esos caminos el archivo `<VAR>_FILE` sencillamente no existía: quien siguiera la recomendación del repo quedaba sin credencial y sin aviso. **Los siete usan ahora `config.SecretoDeEnv`**, y la pregunta quedó hecha guarda permanente en `TestNadieLeeUnTokenNombradoSinElRespaldoDelArchivo` — con control de «miró algo», que se ganó el sueldo en el acto: la primera versión revisó **cero** archivos porque la raíz se pasa como `../..` y su `Name()` empieza con punto, así que el filtro de ocultos se saltaba el repo entero. Sin ese contador habría quedado verde sobre la nada, que es el defecto que la guarda persigue. **LO QUE QUEDA ABIERTO ES UNA DECISIÓN, Y TIENE EVIDENCIA DE HOY.** Los dos lugares que YA hacían bien esto discrepan en la precedencia. `deploy/musubi-tool.sh:38` —y `SecretoDeEnv`, que lo copió— hacen ganar a la **variable**: «una variable puesta a mano es una decisión más explícita». `cmd/musubi/agent_token.go` hace ganar al **archivo**, y su argumento es mejor: «es el único de los dos que puede rotar; si están las dos puestas, la que manda es la que puede sobrevivir a la rotación». **El 2026-09-05 se pagó exactamente eso**: la terminal de gio tenía un `MUSUBI_TOKEN` revocado que le ganó en silencio a un `MUSUBI_TOKEN_FILE` correcto, y el arreglo terminó siendo derivar la variable del archivo (`export MUSUBI_TOKEN="$(cat ~/.musubi/token)"`) — o sea, rodear la precedencia en vez de usarla. Con archivo-gana, ese rodeo sobra. El costo de cambiarla también es real: hoy se puede pisar un archivo con una variable para probar con otro principal, y eso dejaría de funcionar. Las dos salidas son legítimas; lo que NO puede seguir es que el mismo repo enseñe las dos. **Y LA DISCREPANCIA TIENE UNA SEGUNDA DIMENSIÓN, que apareció el mismo día arreglando otra cosa**: no es sólo QUÉ GANA, es TAMBIÉN QUÉ SIGNIFICA UN ARCHIVO DE VARIAS LÍNEAS. Para `cmd/musubi/agent_token.go` (`tokensDeArchivo`) varias líneas son una **lista de tokens, el más VIEJO primero** (se apendea; ver la corrección al pie de A101), y existe justamente para que una rotación tenga fallback. Para `SecretoDeEnv` varias líneas son un **error** — y con buen motivo, medido: el `TrimSpace` saca el `\n` del final y nada más, así que dos líneas devuelven un secreto con un salto ADENTRO, y eso no da 401 sino que `net/http` **se niega a mandar el pedido** con «invalid header field value», un error que apunta a la biblioteca HTTP, o sea al único lugar donde la causa no está. Rechazar es lo correcto acá —inventar el formato multi-token para un camino que no lo tiene sería elegir en silencio entre dos credenciales, que es el defecto de todo este día— pero deja al sufijo `_FILE` significando **dos cosas distintas según quién lo lea**. La decisión de gio tiene que cubrir las dos dimensiones a la vez: qué gana, y qué es un archivo de varias líneas. **2026-09-05 — DECIDIDO Y CERRADO. Gio eligió: GANA EL ARCHIVO en los tres, y un archivo de varias líneas es un ERROR salvo en el del agente.** La razón que decide es la del agente y es de mecanismo, no de gusto: el archivo es el único de los dos que puede rotar. Con eso el rodeo `export MUSUBI_TOKEN="$(cat ~/.musubi/token)"` sobra. **Y apareció un tercer camino que nadie había contado**: `musubi-tool.sh` YA mandaba la PRIMERA LÍNEA de un archivo multi-línea en silencio —medido: viajó un `Bearer` con `exit=0`—, así que las semánticas de `_FILE` eran TRES y no dos. Peor: la primera línea es el token MÁS VIEJO, porque el formato de lista se apenda (ver A109), o sea que elegía justo el que la rotación estaba retirando, y ese camino no tiene reintento. **Lo que se tocó**: `SecretoDeEnv` invertido —y si el archivo está nombrado DECIDE, incluso para fallar: caer a la variable convertiría una configuración rota en una credencial silenciosa distinta de la que se pidió, que es A89 por la puerta de al lado—; `musubi-tool.sh` invertido y rechazando multi-línea; y **los cuatro lugares que TIRABAN el error del archivo** (`dashboard.go` ×2, `shell.go` ×2), que era la parte peligrosa: sin eso el riel decía «falta $MUSUBI_TOKEN» con la variable PUESTA — una causa falsa que manda a arreglar lo que no está roto. **Verificado corriendo, no leyendo**: `deploy/pruebas/precedencia-del-token.sh` levanta un oidor, corre el guion de verdad y mira QUÉ BEARER LLEGÓ. Con las dos puestas viaja `Bearer tok-DEL-ARCHIVO`. Es de comportamiento a propósito, por la lección de A107: una guarda de grep sobre ese guion se dejaría satisfacer por cualquiera de las decenas de veces que dice «archivo» sin elegir nada. Sus dos sabotajes corridos —volver a que gane la variable, y volver a mandar la primera línea— cada uno cazado por la aserción que le toca.

**A103 CERRADO (2026-09-05) — La confirmación del actualizador no podía ver a la mitad de los zombis que decía custodiar: miraba UNA ruta y filtraba por nombre de proceso**

La confirmación de A98 enumeraba con `Get-Process musubi` y se quedaba con los procesos cuyo `Path` fuera `<carpeta>\musubi.exe`. Las dos mitades de esa línea la dejaban ciega justo donde importa. **(1)** El paso [2] de `cambiar-agente.cmd` RENOMBRA el binario en uso, así que el agente anterior sobrevive corriendo `musubi.exe.viejo` — el propio cambiador lo tiene escrito y medido desde el 2026-09-02 y por eso mata las DOS rutas; la confirmación miraba una. **(2)** El nombre de proceso de Windows es el del archivo sin su última extensión, así que ese proceso se llama `musubi.exe` y NO `musubi`: `Get-Process musubi` no lo devuelve nunca. O sea que el chequeo escrito el mismo día para cazar zombis no podía ver al zombi típico. Otra vez la forma dominante: la cautela completa estaba en `cambiar-agente.cmd` y llegó a medias a su hermano. **CERRADO el 2026-09-05.** Los bloques de PowerShell compartidos —`RESOLVER` y `CLASIFICAR`— se mudaron a `deploy/lib-agente-windows.sh`, que cargan por `source` el actualizador y el matador nuevo: tener dos copias es programar la próxima divergencia. `CLASIFICAR` enumera por RUTA, las dos rutas, e imprime las horas en ISO (la salida del incidente decía «09/05/2026 01:14:38» y no había forma de saber si era el 9 de mayo o el 5 de septiembre: el formato sale de la config regional de la máquina remota). Guardas `TestLaClasificacionVeTambienAlZombiDelBinarioRenombrado` y `TestLosDosGuionesDeWindowsCarganElMismoLibYNoUnaCopia`, con sus ocho sabotajes corridos en un worktree limpio — porque medirlos en el árbol compartido dio tres falsos «rojo»: musubi-00 estaba escribiendo un `_test.go` que no compilaba, y con el build roto TODO da distinto de cero. **MEDIDO DESPUÉS por musubi-00 en `davantis-1`, y corrige un matiz**: `Get-Process musubi` da **14** (3 agentes + 11 de la app de escritorio), `Get-Process 'musubi.exe'` da **0**, `Win32_Process` con `Name='musubi.exe'` da **14** y el filtro por `ExecutablePath` da **3**. O sea que `Get-Process musubi` SÍ devuelve el caso normal —importa decirlo, porque el error opuesto sería creer que no sirve para nada—; lo que ninguno de los dos métodos habituales devuelve es el proceso de `musubi.exe.viejo`, cuyo `ProcessName` es `musubi.exe` y cuyo `Name` de WMI es `musubi.exe.viejo`. **Los dos métodos que uno elige primero pierden exactamente el caso central.** Con eso apareció un agujero más, arriba de donde estaba mirando: el RESOLVER enumeraba con `Get-Process musubi`, así que si los únicos procesos del agente fueran zombis de `.viejo` —cambiador renombró, instaló, y `schtasks /run` falló— no encontraba la carpeta y `matar-zombis-agente.sh` quedaba ciego JUSTO en el estado para el que existe. Ahora enumera por la hoja de la ruta. Y la guarda de eso falló dos veces antes de servir: primero la satisfacía la CADENA DE UN MENSAJE DE ERROR que nombra `musubi.exe.viejo`, después se quedaba con la última línea que menciona `$cands` —ese mismo mensaje— y daba rojo por el motivo equivocado. Lo mostró el control sin sabotaje, que es la única línea que distingue «mi guarda funciona» de «acá todo falla».

**A104 CERRADO (2026-09-05) — El mensaje de abajo re-diagnosticaba lo que el de arriba ya había medido, y su remedio empeoraba el caso**

Cuando la confirmación en la máquina falla, el PowerShell devuelve la razón exacta —una de cuatro— y `actualizar-agente-windows.sh` la imprimía… y acto seguido escribía encima: «la versión llegó pero NO quedó ningún agente corriendo: el cambiador probó el binario y la tarea no arrancó», más un `schtasks /run`. Eso es UNA de las cuatro razones, fija. **El 2026-09-05 la máquina estaba en otra**: quedaban zombis, el PowerShell dijo «lo que falta es matar esos procesos» y la línea de abajo lo tapó con una causa falsa y un remedio que EMPEORA el caso — `schtasks /run` agrega un proceso más y deja al zombi vivo latiendo con la versión vieja. Un mensaje genérico encima de uno preciso es peor que ninguno: el preciso costó una medición y el genérico la borra. **CERRADO el 2026-09-05.** El guion ya no re-diagnostica: dice que la razón es la línea de arriba y ofrece el remedio de cada una de las cuatro. Y el remedio de la que apareció existe ahora como herramienta, `deploy/matar-zombis-agente.sh`: mata sólo los procesos arrancados ANTES del binario instalado, **se niega si no queda ninguno del binario nuevo** (matarlos dejaría la máquina sin agente y sin canal para arreglarla) y mata DESPEGADO con ocho segundos de retraso, porque el zombi puede ser el mismo agente que levantó el comando del cerebro y un `Stop-Process` que se lleva a su propio ejecutor no devuelve respuesta — y desde acá «no contestó» se lee igual que «el cerebro se cayó».

**A105 CERRADO (2026-09-05) — La guarda que existe para que ningún scrape quede sin vigilar no ve un `job_name` entre comillas simples — y con eso premia el defecto y castiga el arreglo**

`TestLosJobsVigiladosSonLosQueElRepoDeclara` es la guarda de A73: cruza los `job_name` de `prometheus.yml` contra los que vigila la alerta `ScrapeQueElRepoDeclaraYNoExiste`, porque un job que no llega a desplegarse deja ciego todo lo que dependa de sus métricas y se ve en verde. Su patrón aceptaba `"?`, o sea comillas dobles o nada. **`- job_name: 'altura-db'` es YAML válido y es el estilo de media documentación de Prometheus**, y era invisible. **Medido el 2026-09-05 en las dos direcciones, y la segunda es la que lo hace dañino**: (1) declarar un job con comillas simples y NO sumarlo a la alerta deja la guarda en VERDE — el agujero de A73 exacto, entrando por la puerta que la guarda no mira; (2) declararlo con comillas simples Y sumarlo a la alerta —lo correcto— la hace FALLAR con «la alerta vigila el job "altura-db", que prometheus.yml no declara: nunca va a existir y la alerta queda encendida para siempre», o sea que manda a SACAR la línea buena. Premia el defecto y castiga el arreglo: peor que no mirar. Salió de auditar con `deploy/pruebas/sabotaje.sh` los sabotajes declarados de la familia de guardas que leen archivos NO-Go —46 en 15 archivos, la familia con el peor historial del día— porque el selector mecánico de musubi-00 sólo alcanza literales que viven en un `.go` de producción. **CERRADO el 2026-09-05.** El patrón lee el valor ENTERO hasta el fin de línea y después le saca las comillas, en vez de describir con una clase de caracteres qué puede tener un nombre: una clase se queda corta en silencio, y `"un.job.raro@2"` se leía cortado en el `@`. Y se le agregó el control de «los vi a todos» —contar las líneas `job_name:` sin interpretar el valor—, porque el modo de falla no era una aserción equivocada sino un recorrido que no llegaba. Los dos sabotajes corridos en rojo, con el control sin sabotaje en verde.

**A106 CERRADO (2026-09-05) — La guarda del redespliegue decía en su propio comentario haber cerrado este agujero, y no lo había cerrado: los inodos podían estar sólo en el MENSAJE**

`TestSeVerificaElINODOYNoElIsActive` custodia la lección más cara de `redesplegar-cerebro.sh`, escrita en la cabecera del guion: «`systemctl is-active` decía `active` y el proceso corría un binario BORRADO». Por eso el redespliegue compara el inodo de `/proc/$PID/exe` con el del binario en disco y llama a `volver_atras` si difieren. **La guarda ya había fallado una vez y su comentario lo cuenta**: buscaba los nombres de las variables en todo el archivo y pasaba con el `is-active` de vuelta, porque los nombres seguían apareciendo. El arreglo de entonces fue exigir los tres tokens EN LA MISMA LÍNEA. **No alcanzaba, y el sabotaje declarado lo mostró el 2026-09-05**: cambiar `[[ "$INODO_PROC" == "$INODO_DISCO" ]] \|\| volver_atras "…(inodo $INODO_PROC vs $INODO_DISCO)…"` por `systemctl is-active --quiet musubi-brain \|\| volver_atras "…el mismo mensaje…"` deja una línea que TODAVÍA tiene los tres tokens —el mensaje de diagnóstico nombra las dos variables— y la guarda quedaba en VERDE sobre un redespliegue que vuelve a decidir por `is-active`. O sea: el arreglo de un defecto de «la cadena está en el archivo» se convirtió en el mismo defecto acotado a una línea, y **la explicación del arreglo describe exactamente el mecanismo que lo deja pasar**. **CERRADO el 2026-09-05.** La propiedad es POSICIONAL: los inodos van en lo que se EVALÚA, o sea antes del `volver_atras`; lo que viene después es texto para el humano y no decide nada. Verificado en las dos direcciones con el quinto argumento de `sabotaje.sh`: el sabotaje la pone en rojo, y un cambio correcto —reescribir la comparación con `test` en vez de `[[ ]]`— la deja en verde.

**A107 CERRADO (2026-09-05) — La auditoría de las 46 guardas que leen archivos NO-Go: cuatro más que su propio sabotaje declarado no rompía, y las cuatro por la misma razón**

Salió de correr `deploy/pruebas/sabotaje.sh` sobre la familia de guardas de `internal/mcp` cuyo archivo de producción es un `.sh`, un `.yml`, un `.cmd` o un `.py` — 46 sabotajes declarados en 15 archivos, que el selector mecánico de musubi-00 no alcanza porque sólo mira literales que viven en un `.go` de producción, y que es la familia con el peor historial del día. **Las cuatro tienen la misma forma: la guarda pregunta si un TEXTO está, y el texto está en un lugar que no decide nada.** (1) `TestElRedespliegueNoTipeaLaVersionDeEsquema` exigía `version --esquema` en cualquier parte del guion, y esa cadena aparece TRES veces: en el comentario que explica el arreglo, en el mensaje de aviso, y —la única que ejecuta— en la asignación de `$ESPERADO`. Cambiar esa asignación por `ESPERADO=46`, que es el defecto exacto que la prueba prohíbe, dejaba las otras dos en pie y la guarda en verde. Ahora exige una sustitución `$(… version --esquema …)` en código, no en texto. (2) `TestConstruirNoIntentaCorrerUnBinarioDeOtraPlataforma` exigía `GOHOSTOS`, que aparece en la línea que calcula el valor por defecto de `DESTINO_OS`: reemplazar el `if` entero por `if true; then` la dejaba en verde, y con eso una compilación cruzada vuelve a intentar correr un binario de Windows en Linux. Ahora exige una CONDICIÓN que compare las dos dimensiones contra las del host. (3) `TestElColectorDelRelayCuentaLasSondasIntentadasYNoLasQueContestaron` miraba un PREFIJO: `"atendidas": len(PUERTOS)` se satisface con `"atendidas": len(PUERTOS) - len(caidos)`, que es literalmente el defecto —contar sólo los puertos que contestaron, con lo que `fallidas` supera a `atendidas` y el cerebro descarta el reporte entero—. Un prefijo no identifica un valor: hay infinitas expresiones que empiezan igual y significan lo contrario. Ahora exige la expresión completa. (4) `TestPrepararGuardaLaIdentidadDelRelayYNoMienteSobreLoQueProtege` buscaba «NO protege» en todo el archivo, y esa cadena exacta —con las dos mayúsculas— vive en UN SOLO lugar: el comentario. El LEEME dice «No protege» y la línea de salida «no protege». Borrar las DOS salvedades que el operador ve dejaba la guarda en verde. Ahora mira sin comentarios y sin distinguir mayúsculas: lo que importa es que el guion se lo DIGA a alguien. **CERRADO el 2026-09-05**, las cuatro verificadas en las DOS direcciones con el quinto argumento de `sabotaje.sh` —el sabotaje las pone en rojo Y un cambio correcto las deja en verde—. **Números del lote**: 37 sabotajes corridos, 6 cabos reales (A105, A106 y estos cuatro), y **la mitad de los «verdes» eran anclas mías mal puestas**, no defectos: le pegué a un comentario que la guarda descarta a propósito, a un archivo que la guarda no lee, y a un `poner` que tenía un segundo escritor más abajo. Ningún verde se registró sin leerlo.

**A108 CERRADO (2026-09-05) — El drop que evita que cada alerta de flota salga duplicada se daba por presente con un COMENTARIO — y sus tres piezas podían vivir en scrapes distintos**

`TestElScrapeYElEmpujeNoTraenLoMismo` custodia la receta que hace que el scrape y el empuje OTLP no traigan lo mismo: sin ella cada máquina manda dos series y **cada alerta de flota sale duplicada** —pasó el 2026-08-28 al encender el empuje—. La guarda pedía tres cadenas: `metric_relabel_configs`, el `regex` de las dos familias empujadas, y `action: drop`. **Las pedía sueltas, en todo el archivo.** Dos fallas, la primera medida con el sabotaje declarado: (a) `metric_relabel_configs` aparece en un COMENTARIO de `prometheus.yml` que explica la receta, así que renombrar los DOS bloques reales dejaba la guarda en verde — séptimo caso del día de un texto que nombra la cautela y la satisface; (b) aun sin ese comentario, las tres cadenas podrían vivir en scrapes DISTINTOS: el `action: drop` de un job y el `regex` de otro darían por buena una receta que no existe en ninguno. **CERRADO el 2026-09-05.** Se mira el BLOQUE: desde cada `metric_relabel_configs:` de código hasta el próximo `- job_name:`, y las dos piezas tienen que estar adentro del mismo. Verificado en las dos direcciones — el sabotaje la pone en rojo y reordenar las claves adentro del bloque, que es un cambio legítimo, la deja en verde. **Con esto la auditoría de las 46 queda cerrada**: 46 sabotajes corridos, **7 cabos reales** (A105, A106, los cuatro de A107 y éste), y la mitad de los verdes intermedios fueron anclas mías mal puestas. El patrón único detrás de los siete: **la guarda pregunta si un TEXTO está, y el texto está donde no decide nada** — un comentario, un mensaje de error, un prefijo de la expresión, o un vecino.

**A109 CERRADO (2026-09-05) — Tres afirmaciones del repo que fueron verdad y dejaron de serlo: el orden del archivo de tokens, la causa que da el aviso de arranque, y «`service:` es el último bloque»**

Salieron de una investigación en paralelo sobre los cabos pendientes, y las tres tienen la misma forma — un texto que describe un estado ANTERIOR y se lee como el actual. **(1) EL ARCHIVO DE TOKENS NO TRAE «EL MÁS NUEVO PRIMERO».** Cinco lugares lo afirmaban (`secreto_env.go`, su prueba, y tres filas de este registro). `apendarToken` AGREGA AL FINAL —y su comentario explica por qué: un reemplazo atómico crea una entrada de directorio que no es durable sin fsync del directorio—, así que **la primera línea es el token MÁS VIEJO**. Lo fija `TestElAgenteGuardaElTokenNuevoYLoEstrena` (`cmd/musubi/agent_token_test.go`), que exige `[viejo nuevo]` **—corregido el 2026-09-10: esta fila y el comentario de `secreto_env_test.go` nombraban `TestElTokenNuevoSePersisteAntesDeEstrenarse`, una función que NO existe en el repo—**, y `Usar()` devuelve `viejo`. No es un detalle de redacción: quien lea eso y decida «me quedo con la primera línea» —conclusión razonable, y la que `set /p` de Windows toma sola— elige justo el token que la rotación está retirando, y ninguno de esos caminos reintenta: 401 permanente en vez de un error legible. Corregido en los cinco, con guarda `TestNadieDiceQueElArchivoDeTokensTraeElMasNuevoPrimero` que recorre el repo. La guarda se disparó con su PROPIA documentación en la primera corrida —la trampa de A107 al revés: allá el comentario satisfacía la guarda, acá la rompía—, así que la frase prohibida se arma por partes y no vive escrita en el archivo. **(2) EL AVISO DE ARRANQUE NOMBRABA LA CAUSA EQUIVOCADA.** `avisarQueConfigGobierna` cerraba con «manda el del directorio de trabajo», y en esta máquina es FALSO: los daemons corren sin `MUSUBI_HOME` pero con `CLAUDE_PROJECT_DIR`, así que la raíz sale de la variable y el cwd sólo coincide — medido en `/proc/<pid>/environ`. **El propio A96 lo creía al revés y lo dejó escrito.** Un diagnóstico que nombra la causa equivocada manda a mirar el cwd, que se puede cambiar, en vez de la variable, que decide — y esa línea existe justamente para matar la hipótesis equivocada que costó tres horas. Ahora `workspaceDirConOrigen` devuelve la raíz Y por qué es ésa, y el aviso lo dice. Guarda `TestElOrigenDeLaRaizSeDiceYNoSeAdivina`, con el caso de que los tres orígenes tienen que ser DISTINTOS entre sí: una cadena genérica pasaría las otras aserciones sin informar nada. **(3) EL INSTALADOR DEL CEREBRO SE COMÍA EL BLOQUE `sync`.** `install-musubi-brain.sh` reescribía el bloque `service:` con `sed -i '/^service:/,$d'`, justificado en «'service:' es el último bloque del config generado por 'musubi init'». Hoy `Default().Marshal()` pone `service:` en la línea 119 y `sync:` en la 123: medido generando el archivo, el `sed` lo dejaba en 118 líneas y **el bloque `sync` desaparecía**. O sea que re-correr el instalador borraba la configuración de sync del cerebro en silencio, y el `.bak` de al lado se pisa en cada corrida. Ahora un `awk` borra sólo hasta la próxima clave de primer nivel, y se escribe con `cat >` y no con `mv` para conservar inodo y etiqueta (A82 y la lección de SELinux). Guarda `TestElInstaladorDelCerebroNoSeComeLoQueVieneDespuesDeService`, con la contraparte de que el bloque `service` se sigue escribiendo — si no, «arreglarlo» borrándolo entero pasaría la guarda dejando al cerebro sin daemon. Las tres con su sabotaje corrido y su control en verde.

**A110 CERRADO (2026-09-05) — La guarda del verificador de blindaje fuera de Linux la satisfacía un COMENTARIO, y el sabotaje que su propio doc nombraba no podía compilar**

`TestElVerificadorSeCallaFueraDeLinux` custodia que `musubi agent --revisar-blindaje` se CALLE fuera de Linux: `ReadWritePaths` es una directiva de systemd, y en un Windows —dos de las tres máquinas de esta flota— emitiría `ReadWritePaths=C:\Users\gio\...`, que es un consejo equivocado dicho con confianza, el modo de falla exacto que A54 existe para cerrar. La prueba leía `blindaje.go`, cortaba el cuerpo de `revisarBlindajeDelAgente` y pedía que contuviera el literal `runtime.GOOS != "linux"`. **Medido el 2026-09-05 con el sabotaje más plausible que hay** —comentar la guarda para probar el otro camino, que es un debug que cualquiera commitea sin querer: `// if runtime.GOOS != "linux" {` seguido de `if false {`. El paquete COMPILA, el binario vuelve a escupir directivas de systemd sobre rutas con backslash, y la prueba quedaba en **VERDE**, porque el literal seguía ahí — en el comentario. Es la falla 2 de `deploy/pruebas/sabotaje.sh`. **Y el sabotaje que el propio doc nombraba («quitar la guarda») NO PUEDE COMPILAR**: los dos únicos usos de `runtime` en el archivo viven dentro de ese bloque, así que borrarlo deja el import huérfano — un rojo por build roto se lee igual que un rojo por guarda que funciona (falla 5), o sea que el doc mandaba a comprobar la red con un gesto que nunca la comprueba. **CERRADO el 2026-09-05 (66f24ae).** El arreglo no es endurecer el grep: el sistema operativo sale a un seam (`sistemaDelAgente`), como ya se hizo con el reloj del agente, y la prueba EJECUTA la función con `windows` y `darwin` y mide lo que hace. Eso cierra las dos direcciones a la vez — un comentario ya no la engaña, y una reescritura legítima (un `switch`, un helper `esLinux()`, un build tag) tampoco la pone en rojo. Cuatro sabotajes corridos, **dos defectos distintos**: `if false` / la versión comentada / la condición invertida dan rojo en tres aserciones (código ≠ 0, habló de `ReadWritePaths`, no dijo de qué sistema hablaba) y **dos de esas tres no dependen de que esta máquina esté sin blindar**; y `if true` —callarse en TODAS las plataformas, el defecto que los dos primeros brazos no ven— da rojo con un mensaje distinto, y por eso existe el tercer brazo. La otra dirección probada en las cuatro corridas. **Y hay un modo de no-compilar que es ESTRUCTURAL y explica los 12 sabotajes que habían quedado sin veredicto**: cuando la guarda es el ÚNICO lector de una variable o el único uso de un import, borrarla deja `declared and not used` / `imported and not used`, así que el sabotaje literal no puede compilar nunca. La salida es no tocar la guarda: apagarle la ENTRADA o INVERTIRLA. Corregido también el doc de `cmd/musubi/servicios_test.go`, que decía «sacar el `if !vivo`» — **y el hermano `internal/memory/latido_test.go` ofrece la misma frase y ahí SÍ compila**, porque en ese archivo `vivo` se vuelve a leer más abajo: la misma oración, verdadera en un lado y falsa en el otro, y la diferencia no es la guarda sino cuántos lectores tiene la variable. **Y una falla 8 nueva en la herramienta (a3af5ea): una guarda NEGATIVA no se sabotea sacando lo prohibido, se sabotea agregándolo** — sacar lo prohibido es un no-op y su verde dice «no la toqué», no «no cubre». Dos de los «hallazgos» de la auditoría del día eran esto y su hermana (apuntarle a la prueba que ejercita el MÉTODO cuando el sabotaje toca al LLAMADOR), así que el veredicto VERDE del guion ahora ofrece esas dos explicaciones —con el grep para encontrar la hermana— antes de acusar a la guarda.

**A111 CERRADO (2026-09-05) — El script de redespliegue que CORRE en el cerebro está a la mitad del del repo, y su verificación de la migración está muerta desde el esquema 38 — pasó así en los seis redespliegues del 4 y del 5**

Medido el 2026-09-05 preparando el esquema 46 → 47. `/home/musubi/redesplegar-cerebro.sh` tiene **9690 bytes contra 19469** del repo, y dos defectos reales. **(1) La verificación de la migración no verifica nada**: dice `[[ "$ESQUEMA" -ge 37 ]] \|\| volver_atras "la migración no corrió: el esquema quedó en $ESQUEMA y se esperaba 37"`. Con esquema 46 y con 47 esa condición es **vacuamente cierta**, así que pasa aunque la migración no haya corrido — y pasó así en los seis redespliegues que dejaron `musubi.antes-de-*` el 4 y el 5. Es la forma exacta de A107 (una comprobación que se satisface sin comprobar) y encima el arreglo YA ESTÁ EN EL REPO —le pregunta `version --esquema` al binario y compara por IGUALDAD, con el tercer estado «este binario no sabe decirlo»— y no llegó a la máquina, que es A102 otra vez con otro archivo. **(2) La receta de vuelta atrás a mano restaura la base SIEMPRE** (`cp -a $RESPALDO $BASE`), así que tirar de ella cuesta todo lo que el cerebro escribió desde el respaldo incluso cuando el esquema no cambió; el repo ya distingue los dos casos (74f4239). Lo que allá SÍ está y es sólido: la verificación por INODO de `/proc/$PID/exe` contra el archivo en disco llama a `volver_atras` y no es un aviso, y el `/healthz` exige 200 y no «cualquier respuesta». **LA DERIVA NO ES GENERAL, Y ESO ES LO QUE LA HACE INVISIBLE**: de los dos scripts derivados que viven en el server, `/usr/local/bin/musubi-backup` coincide **byte a byte** con `deploy/musubi-backup.sh` (`631b9bd…`, 8318 bytes) y el del redespliegue no. Uno se mantiene al día y el otro no, y **nada los compara**: `deploy/verificar-despliegue.sh` nació de A73 justamente para cruzar lo que el repo dice contra lo que el servidor corre, y cruza las reglas de alerta y no los scripts —el hermano sin la guarda, otra vez—. Su contrato explica por qué (le pregunta a las APIs y no a los archivos, porque un archivo correcto que Prometheus no releyó se ve igual que uno bueno), y para un script de shell esa razón no aplica: no hay daemon que lo relea, el archivo ES lo que corre en el momento en que se lo invoca. **Y EL REDESPLIEGUE NO PUEDE SALIR POR EL CANAL DEL AGENTE**, que es el otro hallazgo de la misma medición: `musubi_fleet_exec` en `musubi-server` corre como `uid=1000(musubi)` y `sudo -n true` contesta «the "no new privileges" flag is set, which prevents sudo from running as root», así que la unidad lo cierra por diseño y `redesplegar-cerebro.sh` exige EUID 0. El server tampoco tiene repo ni Go (sí `curl`, `wget`, `scp`, `rsync`, `base64`, `python3`), así que hay que cruzarle los ~34 MB desde afuera. El binario del esquema 47 está armado y verificado: `0.131.0-flota.d6f623d`, sha256 `05ab835050e9e1f3ba9b57836f40c7257d8c722c21d6f40ce09b8f144ba62fe2`, reproducible (dos builds del árbol limpio dieron el mismo sha). **CORRECCIÓN DE LA MISMA FECHA:** acá seguía «y sin el sufijo `-sucio` que `construir.sh` le pone solo cuando el árbol tiene cambios sin commitear, que es la prueba de que no se lleva trabajo de nadie», **y eso era FALSO** — ver A114. El chequeo usaba `git diff`, que NO ve los archivos sin trackear, y `go build` los compila igual: un `.go` que no está en ningún commit viajaba adentro del binario con la versión declarando que el árbol estaba limpio. La conclusión resultó cierta porque el árbol estaba limpio de verdad, no por el razonamiento — que es la peor forma de tener razón, y la frase ya estaba escrita acá y en un mensaje a gio sobre un binario que se iba a desplegar. La prueba que sí vale es el `vcs.modified=false` que Go embute en el binario y se lee con `go version -m`. **Y un sha nunca viaja solo: viaja con su commit.** `d6f623d` quedó viejo en horas —entre dos commits de ese día el único cambio fue el RUNBOOK y el sha cambió igual, porque la versión embute el commit— y reproduce desde un clon o checkout completo en ESE commit, **no** desde un git worktree: ahí Go no estampa `vcs` en absoluto y el módulo queda en `(devel)`, así que la respuesta no es «distinta», es «ninguna». **2026-09-05 — LA MITAD DE REPO, CERRADA. Y el arreglo no fue la deriva, fue por qué derivó.** De los dos guiones derivados, el que coincidía byte a byte tenía compuerta de sha256 en `install-musubi-brain.sh` y el que derivó llegó a mano y no lo instalaba nadie: **la diferencia no fue el cuidado de nadie, fue el mecanismo**, así que arreglar sólo la copia vieja habría dejado el mismo agujero para el próximo redespliegue. Tres piezas. **(1) `verificar-despliegue.sh` ya cruza los guiones**, que es el hermano sin la guarda que este registro viene repitiendo: nació de A73 para cruzar repo contra producción y cruzaba las reglas de alerta y no los scripts. Su contrato daba la razón —le pregunta a las APIs y no a los archivos, porque un archivo que Prometheus no releyó se ve igual que uno bueno— **y esa razón vale para una configuración que lee un daemon y no para un guion de shell**: no hay quien lo relea, el archivo ES lo que corre cuando se lo invoca. Corregido el ítem del contrato, no agregado como excepción al final. Y son **cuatro respuestas y no dos**: `corre_alla` se traga los errores con `\|\| true`, así que `sha_alla` devuelve el sha, o `AUSENTE`, o `ILEGIBLE`, o vacío, y el vacío sale por `dudoso` (exit 2) — si no, la sección entera se pondría verde el día que no haya ssh. **(2) El redespliegue tiene instalador**, igual que el backup, con `REDESPLIEGUE_SHA256` pineado y su guarda de frescura `TestElPinDelGuionDeRedespliegueEsElVerdadero`, hermana de la del backup — que ya se pudrió una vez, el mismo día que se creó y por el mismo autor que había avisado por escrito. **(3) Y va a `/usr/local/sbin`, no al home de `musubi`, que es un hallazgo aparte y más serio que la deriva.** El guion se corre con `sudo` y vivía en `/home/musubi/`: un archivo que ejecuta root en un directorio que escribe el uid 1000 — **el mismo uid con el que corre `musubi_fleet_exec` en ese servidor**, medido en esta misma fila. Quien alcance el canal del agente podía dejar código escrito ahí y esperar al próximo redespliegue. **Medido después, y la medición cambió la guarda**: ninguna unidad de systemd ni entrada de cron cruza el límite hoy (las dos unidades que apuntan a `/home` corren con `User=musubi`, y no hay nada en `/etc/cron.d`, `/etc/crontab` ni el cron de root), así que la exposición es exactamente ésta y no hay una segunda puerta; `/home/musubi` es `drwx------`, o sea que no es «cualquier usuario» sino específicamente el uid del agente; **pero son DIECISÉIS archivos ejecutables con la misma forma** en ese directorio —`arreglar-principals.py`, `backup-secrets.sh`, `b1-instalar-timer.sh`, `b1-adjudicar.sh` entre otros—, así que la propiedad que vale custodiar no es «el redespliegue está en `/usr/local/sbin`» sino **«ningún destino de instalación cuelga de `/home`»**, y eso es lo que exige la guarda. La copia vieja NO se borra sola —la puso una persona— pero el instalador avisa y el verificador la marca en rojo aunque su contenido esté al día: el problema no es qué dice, es quién puede reescribirla. **Y una guarda de un piso más arriba**, porque agregar una fila a mano dejaba el mismo agujero para el TERCER guion, que es A93 otra vez: `TestCadaGuionQueSeInstalaEnElServidorSeCompara` **deriva la lista** del instalador —todo `install -m … "$DESTINO"` **de código**, resuelto a su ruta— y exige que esté fuera de `/home` y presente en la tabla. El binario del cerebro es la única excepción y está nombrada con su razón (el repo no lo trae, se compila; su deriva la mira `musubi version`). **Ocho sabotajes corridos, ocho rojos, tres con su otra dirección**, y uno era mío: escribí la membresía como `strings.Contains` sobre TODO el verificador, así que **un comentario que nombrara la ruta la habría satisfecho** — el defecto dominante del día, en la guarda que existe justo para cerrarlo. Lo cazó saboteando con la ruta mudada a un comentario. Se agregó además `deploy/pruebas/guiones-derivados.sh`, que **extrae `sha_alla` del archivo de producción y la corre**: un grep quedaría satisfecho porque la función menciona las tres cadenas y el `case` las lista, y saboteando el escape del `$1` del awk se ve que devuelve vacío —o sea «no pude preguntar» sobre archivos que están—. **LO QUE QUEDA ES LA MÁQUINA Y ES DE gio.** Ojo: el binario `0.131.0-flota.d6f623d` de más arriba quedó viejo (HEAD se movió), hay que rearmarlo del árbol limpio. Y el verificador va a dar DOS rojos ciertos hasta que se cruce: `/usr/local/sbin/redesplegar-cerebro.sh` todavía no existe y el legado sigue en `/home/musubi/` con sus 9690 bytes del 2 de septiembre. **2026-09-05 — CERRADO TAMBIÉN EN LA MÁQUINA.** gio corrió el redespliegue (el `sudo` del servidor pide clave, así que no podía salir por acá ni por el canal del agente). Verificado desde el repo con `MUSUBI_SSH=musubi-server ./deploy/verificar-despliegue.sh`, **salida 0**: `/usr/local/sbin/redesplegar-cerebro.sh` coincide byte a byte con el del repo, no quedó copia en el home de `musubi`, y el cerebro corre `0.131.0-flota.d532172`. **Y la verificación de la migración —lo que esta fila denunciaba como muerto— por fin verificó de verdad**: esquema en disco **47** contra el **47** que declara el binario, comparado por IGUALDAD y no con el `-ge 37` vacuamente cierto que pasó en los seis redespliegues anteriores. `healthz=200`, punto de retorno en `pre-redespliegue-20260905-180913.db` y `musubi.antes-de-20260905-180913`, las cuatro máquinas de la flota reportando después del reinicio, y `musubi_fleet_device_token_rotable` —la capacidad que trae el esquema 47— ya expone su serie.

**A112 CERRADO (2026-09-05) — La mitad reciente de ESTE registro no se renderizaba como tabla, y la guarda que existe para eso contaba 47 filas y decía que estaba todo bien**

Encontrado el 2026-09-05 corriendo el sabotaje sobre `TestTodaFilaDeAbiertoTieneLasCeldasDeSuEncabezado` antes de creerle a su verde — le saqué una celda a una fila recién agregada y **la guarda no se movió**. Dos defectos encadenados. **(1) LA TABLA ESTABA PARTIDA EN A92.** Su fila había quedado sin la barra de cierre ni la celda de dueño, y detrás venía —adentro de la tabla— una línea en blanco, un blockquote de corrección (`> **CORRECCIÓN DE UNA MEDICIÓN MÍA…**`, sobre el `49b26b2` que medí mal) y una línea de prosa suelta. En Markdown **un blanco TERMINA la tabla**, así que de A93 en adelante las filas se dibujaban como texto suelto con barras verticales: **dieciséis filas —A93 … A111, o sea todo lo del 4 y el 5 de septiembre— dejaron de leerse como registro** justo en lo más reciente, que es lo que alguien abre primero. Es el daño de B20 (una celda que el renderizador se come) multiplicado por dieciséis. **(2) LA GUARDA NO PODÍA VERLO, POR DOS RAZONES DISTINTAS.** Su `esFila` exige que la línea empiece Y termine en barra vertical, así que la fila de A92 no era «fila» sino «una línea cualquiera» y caía en el `case esperadas > 0: esperadas = 0` — «se terminó la tabla», callado. Y su chequeo de la línea en blanco mira sólo la PRÓXIMA línea no vacía para decidir si la tabla sigue: acá esa línea era el blockquote, así que concluyó que la tabla había terminado de verdad. **Y su control de «miró algo» lo aprobaba**: pedía al menos 3 tablas y 30 filas, y había 4 tablas y 47 filas contadas — un umbral fijo que el archivo ya había superado hace tiempo, así que el control decía «revisé bastante» mientras un tercio de la tabla 1 no se revisaba. **CERRADO el 2026-09-05.** La corrección quedó PLEGADA adentro de la celda de A92 —una corrección va en la celda de su fila, nunca como bloque suelto entre filas— y A92 recuperó su barra de cierre y su dueño. Y la guarda tiene un control nuevo que no envejece: **toda fila con número de registro del archivo tiene que estar entre las visitadas**, y si falta se la NOMBRA — con eso «algo no se revisó» pasa a ser «buscá la fila anterior a A93». Se cuenta contra lo que el archivo TIENE, no contra un número escrito a mano. Verificado con tres sabotajes: sacarle la barra de cierre a A92 pone en rojo el control nuevo y **sólo** ese —17 filas nombradas, A92 incluida—, sacarle una celda pone en rojo la cuenta de celdas, y meter un blanco entre dos filas pone en rojo el chequeo del blanco; los tres con mensajes distintos, así que son tres defectos y no uno contado tres veces. La otra dirección también: agregar una fila nueva bien formada la deja en verde, o sea que el crecimiento normal del registro no la molesta. **Y esta fila se rompió a sí misma dos veces mientras la escribía**, las dos cazadas por la guarda nueva: primero por llevar barras verticales crudas adentro de backticks —que NO protegen, que es el defecto original de B20— y después porque mi propio re-pegado se comió un separador. **La lección de método es la que más vale**: esta guarda ya había fallado DOS veces por dejar de mirar, las dos veces se arregló, y las dos veces el arreglo se dio por bueno sin sabotearlo. Un umbral fijo como control de cobertura es un falso verde con fecha de vencimiento: el día que el archivo lo supera, el control sigue contestando «sí» y deja de significar nada.

**A113 CERRADO (2026-09-05) — `musubi-alerts-flota.yml` está desplegado A MEDIAS —faltan 3 de 27— y una de las tres que faltan es justamente la alerta que avisaría de esto**

Medido el 2026-09-05 con `MUSUBI_SSH=musubi-server ./deploy/verificar-despliegue.sh`, la primera corrida contra el servidor después de A111. **Lo medido, sin interpretar:** Prometheus tiene 44 reglas cargadas y el repo declara 52; las 20 que se despliegan «siempre» están todas; de `musubi-alerts-flota.yml` hay **24 de 27** y faltan `CoberturaDelSlaSeCayo`, `PoliticaFrenadaPorConsentimiento` y `ReglasDelSlaSinDesplegar`; y las recording rules del SLA son **11 contra las 14** que declara `musubi-recording.yml`. Las tres que faltan entraron con `62d4b65` (A93) y `ad2ee9b` (A91): **cerradas en el repo y nunca llegadas a la máquina**, que es A102 y A111 otra vez con otros archivos. **LA FORMA ES LA DE A73 Y ESTA VEZ SE PUEDE VER EL DAÑO.** `ReglasDelSlaSinDesplegar` existe para decir exactamente una cosa —«las recording rules del SLA que corren no son las que declara el repo»— y el hueco que vigila **está abierto ahora mismo**: 11 contra 14. No es que la alerta esté sin desplegar y no pase nada; está sin desplegar Y el defecto que reportaría es real y lleva horas ahí sin que nadie se entere. Una alarma que no está desplegada no es una alarma que falta: es un hueco que se ve en verde. **Y LA PARTE QUE TODAVÍA ES INFERENCIA, DICHA COMO TAL.** El repo cruza los conteos a propósito desde A93 —`ReglasDeFlotaSinDesplegar` vive en `musubi-alerts.yml` y hoy espera **27**, y `ReglasDelSlaSinDesplegar` vive en el archivo de flota y espera 14—, y `TestCadaArchivoDeReglasCustodiaElConteoDelOtro` mantiene esos números frescos EN EL REPO. En el servidor hay 24 cargadas, así que si el `musubi-alerts.yml` desplegado esperara 27 **`ReglasDeFlotaSinDesplegar` tendría que estar disparada — y no lo está**: las que disparan son `DiscoPorLlenarse`, `MusubiSiempreViva` y `ServicioCaido`. De ahí la inferencia: el archivo desplegado sigue esperando el conteo viejo, o sea que **un archivo viejo certifica su propio despliegue incompleto**, y el cruce entre familias no protege contra eso porque el número viaja adentro del mismo archivo que quedó atrás. Lo que la deja como inferencia y no como medición: el `for:` de esas alertas es de 30 min y el verificador sólo lista las que YA disparan, no las pendientes. **Lo resuelve una línea**, y hace falta ssh: `ssh musubi-server 'grep -A2 ReglasDeFlotaSinDesplegar /etc/prometheus/*.yml \| grep -oE "!= *[0-9]+"'` — si dice 24, la inferencia se confirma y esto deja de ser «faltan reglas» para ser «la guarda cruzada tiene un punto ciego estructural». **Por qué no se vio antes**: `verificar-despliegue.sh` SÍ compara las reglas —para eso nació en A73— y funciona; lo que no hay es quién lo corra sin que alguien lo pida. La corrida de hoy salió de A111 y por casualidad. **CONFIRMADO el 2026-09-05, y es peor que «faltan tres reglas».** El conteo desplegado da **`!= 24`**, así que la inferencia se sostiene. Pero al mirarlo entero aparecieron **TRES archivos viejos, no uno**, y sus fechas cuentan la historia: `musubi-alerts.yml` del 4-09 01:15 (20 alertas, y su cruce espera 24 para flota cuando el repo declara 27), `musubi-alerts-flota.yml` del 4-09 14:09 (24 alertas contra 27, y `ReglasDelSlaSinDesplegar` **no está en el archivo en absoluto** —grep da 0—), y `musubi-recording.yml` del 4-09 23:13 (11 recording del SLA contra 14). **EL PUNTO CIEGO ES ESTRUCTURAL Y NO ES UN OLVIDO.** El cruce de A93 —cada archivo custodia el conteo del otro— protege contra que se quede viejo UN archivo. **Pero el despliegue los copia juntos**, así que se quedan viejos JUNTOS: el `musubi-alerts.yml` viejo espera 24 y el `musubi-alerts-flota.yml` viejo tiene exactamente 24, con lo cual **`ReglasDeFlotaSinDesplegar` está en verde precisamente porque el despliegue entero está atrasado**. La guarda no falla por estar mal escrita; falla porque las dos mitades que se vigilan viajan en el mismo paquete, y un número que viaja con lo que vigila no lo vigila. La defensa que sí funcionó es la que NO viaja: `verificar-despliegue.sh` compara contra el repo, que es la única punta que no se copia — y por eso lo vio en la primera corrida. **Y hay una medición que lo dice mejor que cualquier explicación: el `musubi-alerts.yml` desplegado difiere del repo en UN SOLO RENGLÓN, y ese renglón es el número de la guarda** —`!= 24` contra `!= 27`—. Los dos archivos pesan los mismos 23912 bytes, porque «24» y «27» ocupan dos caracteres. O sea que el archivo que vigila el despliegue del otro estaba **al día en todo salvo en la única cifra con la que vigila**, y guardaba justamente el valor que hace pasar el despliegue incompleto por correcto. No se quedó viejo el archivo: se quedó vieja la expectativa, que es lo único que ese archivo aporta a esta pregunta. **Lo que se necesita para arreglarlo NO es root**: el directorio es `/home/musubi/musubi-prometheus/rules/` y es del usuario `musubi` (`rw-r--r-- musubi:musubi`), así que cruzar los tres archivos y recargar Prometheus se hace sin sudo. **Ojo con SELinux al cruzarlos**: hay que escribirlos con `cat > archivo` y no con `scp`/`install`/`mv` encima, porque un archivo nuevo estrena etiqueta y el contenedor deja de leerlo — y un reload con archivos ilegibles contesta 200 y carga CERO reglas, que es el modo de falla que `preparar.sh` documenta. Después hay que comprobar el conteo cargado por la API, no que el reload haya dicho OK. **Nota de alcance**: el otro rojo de la misma corrida —el guion del redespliegue— es A111 y está pendiente de gio; éste es independiente y **no lo arregla el redespliegue del cerebro**: son archivos de reglas de Prometheus, no el binario. **2026-09-05 — CERRADO.** Los tres archivos cruzados con `cat >` —conservando inodo y etiqueta `container_file_t`, con respaldo `*.bak-20260905-180959` de los tres antes de tocarlos— y Prometheus recargado. **Comprobado por la API y no por el reload**, que es la parte que importa: un reload sobre archivos ilegibles contesta 200 y carga CERO reglas. Cargadas ahora: `musubi-alerts-flota.yml` **27** (eran 24), `musubi-alerts.yml` 20, `musubi-recording.yml` **14** (eran 11); las cuatro alertas presentes, incluidas las tres que faltaban y `ReglasDeFlotaSinDesplegar`, que ahora espera 27 y tiene 27. `verificar-despliegue.sh` sale **0**. Antes de cruzarlo se verificó que ninguna de las tres alertas nuevas dependiera de métricas del esquema 47 —cero referencias a `token_rotable`/`token_fuente` en los tres archivos— y que `musubi_fleet_policy_actions_total` ya existiera en el cerebro viejo, así que este arreglo era de verdad independiente del redespliegue.

**A114 CERRADO (2026-09-05) — `construir.sh` declaraba limpio un binario que se llevaba código sin commitear — y la frase «sin sufijo `-sucio`» ya estaba escrita en este registro y en un mensaje a gio, sobre un binario que se iba a desplegar**

La cabecera de `construir.sh` dice que un build sucio «no se prohíbe —a veces hace falta probar algo rápido— se DECLARA», porque un binario con cambios sin commitear no se puede reconstruir: el commit que anuncia NO es el código que corre. Ese contrato se apoyaba en `git diff --quiet && git diff --cached --quiet`, y **`git diff` no ve los archivos SIN TRACKEAR** mientras `go build` compila todo el `.go` del directorio, rastreado o no. Así que el caso PEOR —código que se despliega y no está en NINGÚN commit, el único que no se puede auditar ni reproducir después— era exactamente el que el guion daba por limpio. Medido el 2026-09-05 en un clon aislado con un `cmd/musubi/zz_chivato.go` sin trackear: `git status --short` lo muestra, el chequeo viejo dice LIMPIO, la versión sale `0.131.0-flota.ac75fec` **sin** `-sucio`, el **sha256 CAMBIA** (o sea que el archivo viajó adentro) y el `vcs.modified` que Go embute solo dice **`true`** — lo cazaba, y nadie lo miraba. **DÓNDE DOLIÓ:** la frase «sin el sufijo `-sucio`, que es la prueba de que no se lleva trabajo de nadie» estaba escrita en la fila de A111 y en un mensaje a gio sobre el binario del esquema 47. Los dos binarios en cuestión estaban limpios de verdad, así que la conclusión sobrevivió — **por suerte y no por el razonamiento, que es la peor forma de tener razón.** **CERRADO el 2026-09-05.** El arreglo no fue calcular mejor: fue dejar de calcular dos veces. Había DOS respuestas a «¿estaba limpio el árbol?» —el sufijo que decide el guion y el sello que pone Go— y no se comparaban; dos fuentes de verdad sobre la misma pregunta es cómo se podre una herramienta. Ahora el sufijo arranca como CONJETURA (con `git status --porcelain`, que además es la misma semántica de Go) y después se **CORRIGE contra el sello**: si discrepan, manda el sello —es lo que viajó adentro— y el guion relinkea, avisa que su propio chequeo tiene un defecto, y recién entonces imprime la versión y el sha. Relinkear cuesta ~3 s medidos, porque la compilación está en caché y sólo se paga el link. **Con eso el sufijo deja de ser una afirmación sobre el árbol y pasa a ser una lectura de lo que de verdad se compiló**, y una conjetura rota en cualquiera de las dos direcciones queda curada sola. Se agregó también que el guion DIGA qué lo ensucia (la lista, no sólo el sufijo: con los sin trackear adentro del chequeo, la causa más probable es un archivo que alguien olvidó) y que el sha se imprima UNA sola vez, la del artefacto final — antes salía el sha equivocado y después el corregido, y quien copiara el primero pinearía un archivo que ya no existe. **Y UN HALLAZGO HERMANO, MÁS PELIGROSO QUE EL DEL SUFIJO:** el sha256 **no es una propiedad del commit**, es una propiedad de (commit, tipo de checkout). Medido con el MISMO commit: checkout normal y clon fresco dan `fd4bedb202ad7ffa…` los dos, y un **git worktree** da `81d5e74a2ce0c6ef…`. La causa la dice `go version -m`: en un worktree el módulo es `(devel)` y NO aparece ninguno de los sellos `vcs=git` / `vcs.revision` / `vcs.time` / `vcs.modified`; en un checkout de verdad están los cuatro, y van adentro del binario. Dos consecuencias que hay que decir donde vive el pin: **(a)** un verificador honesto que compile en un worktree ve un mismatch y lo lee como binario adulterado —casi le dije al par que su sha estaba mal por esto—; y **(b)** en un worktree el sello no dice «limpio», **no dice nada**, así que preguntar «¿`modified` es `false`?» y leer la ausencia como un sí es la falla 5 de `deploy/pruebas/sabotaje.sh` con otro traje. El guion ahora distingue los tres estados y avisa fuerte en el vacío. **LA GUARDA NO ES UN GREP, A PROPÓSITO.** Un grep de `--porcelain` lo satisfacería un comentario —el defecto dominante del día, nueve veces— y encima habría puesto en ROJO el arreglo bueno, porque la palabra «untracked» ya no aparece en el guion: la falla 7. Se mide conducta con un arnés, `deploy/pruebas/sufijo-sucio.sh`, cableado por `TestUnBinarioConCodigoSinCommitearLoDiceEnSuVersion`. Corre en un CLON —nunca en un worktree, por lo de arriba—, comprueba las dos direcciones **y la premisa**: que el archivo sin trackear de verdad cambie el binario, comparando los dos sha. Sin esa tercera aserción el arnés mediría la etiqueta y no el peligro. Sabotajes: con la conjetura vieja Y el relink anulado sale en 1 con «UN BINARIO QUE SE LLEVA CÓDIGO SIN COMMITEAR NO SALIÓ MARCADO»; la reescritura legítima de la conjetura (`git status -s`) lo deja en verde. Y uno que NO lo pone en rojo, dejado escrito adentro del arnés para que ese verde no se lea como hueco: marcar SIEMPRE queda curado por el relink, porque el sufijo es una lectura y no una afirmación. **Dos errores míos durante el arreglo, los dos del catálogo de este repo:** el mensaje de error del arnés llevaba backticks adentro de un `echo` con comillas dobles, **así que bash los EJECUTÓ** y la salida traía el resultado de `git diff` incrustado; y medí el código de salida con `$?` después de un pipe, o sea el del `tail`. Las dos son señales con la forma de la respuesta contestando otra pregunta, adentro de la herramienta escrita para cazar eso.

**A115 CERRADO (2026-09-05) — La única defensa que caza «arreglado en el repo, nunca llegado a la máquina» corre sólo cuando un humano se acuerda — y todas las que corren solas tienen su expectativa adentro del paquete que vigilan**

**La medición, del 2026-09-05.** `verificar-despliegue.sh` encontró A111 y A113 en su primera corrida contra el servidor en días, y esa corrida salió de casualidad —yo estaba cerrando otra cosa—. Lo que había estado pasando mientras tanto: las reglas de flota llevaban **desde el 4-09 desplegadas a medias** (24 de 27) con la alarma correspondiente en VERDE, y el guion del redespliegue llevaba **desde el 2-09** a la mitad del del repo con su verificación de la migración muerta, que pasó así en seis redespliegues. **Y no lo corre nada**: cero menciones en `.github/`, cero timers de usuario y cero entradas de cron, en las DOS máquinas — comprobado, no supuesto. No es por falta de dónde: el servidor tiene 19 timers y cinco entradas de cron andando. **POR QUÉ LAS GUARDAS QUE SÍ CORREN SOLAS NO ALCANZAN, QUE ES EL CONTENIDO DE ESTA FILA.** Hay tres desatendidas y las tres tienen la expectativa adentro de lo que vigilan. (1) `ReglasDeFlotaSinDesplegar` y `ReglasDelCerebroSinDesplegar` se custodian cruzadas —cada archivo guarda el conteo del otro, que fue la respuesta correcta de A93— **pero el despliegue las copia juntas, así que envejecen juntas y sus dos números se siguen dando la razón**. Medido: el `musubi-alerts.yml` desplegado difería del repo en UN renglón, `!= 24` contra `!= 27`, con los dos archivos pesando los mismos 23912 bytes. La guarda estaba en verde precisamente porque el despliegue entero estaba atrasado. (2) La comparación de versión del cerebro mira `VERSION`, que lo bumpea una persona (dicho ya en A93 y en A109). (3) `musubi_fleet_device_agent_stale` mira los agentes, no lo que se despliega en el servidor. **La propiedad que falta es una sola: la expectativa tiene que viajar en un paquete DISTINTO del que vigila.** Lo único que hoy la cumple es el repo, porque el repo no se copia a la máquina — y por eso lo vio el verificador y no lo vio ninguna alerta. **LAS SALIDAS, QUE SON UNA DECISIÓN Y NO UN TRÁMITE.** (a) **Un timer en la máquina de gio**, que es la que tiene repo y ssh. Barato y funciona hoy. Su defecto es real y ya lo pagamos en B13: es una estación de trabajo, no un servidor —se la midió fuera de línea el mismo 5-09— y un programador que no está siempre encendido convierte «sin novedad» en «todo bien». (b) **Un job de CI programado**, que no depende de ninguna máquina de la casa, pero necesita que el runner entre al tailnet. (c) **Que la expectativa viaje en el BINARIO**: el cerebro embute en compilación los conteos —o los sha— que el repo declara y los expone como métrica, y la alerta compara `prometheus_rule_group_rules` contra eso. Rompe exactamente el acoplamiento que falló hoy, porque el binario y las reglas se despliegan con mecanismos distintos (`redesplegar-cerebro.sh` contra `preparar.sh`); no cubre desplegar todo junto desde un commit viejo, que es un problema menor y lo mira la comparación de versión. **(d) Y ésta hace falta con cualquiera de las tres**: que quien corra la comparación empuje un latido, y que una alerta suene cuando ese latido se pone viejo. Sin eso, elegir (a), (b) o (c) sólo mueve el silencio de lugar — «nadie lo corrió» seguiría siendo invisible, que es la forma exacta de lo que esta fila describe. El latido lo evalúa Prometheus, que vive en el servidor, así que para (a) es un verdadero dead-man externo y no el vigilante adentro del cajón. **2026-09-05 — CONSTRUIDO (a) + (d), y desplegado.** `deploy/comparar-y-latir.sh` corre el verificador y empuja dos gauges por OTLP con su código de salida; las tres alertas nuevas viven en `musubi-alerts.yml` (20 → 23, con el conteo cruzado del archivo de flota actualizado a 23) y ya están cargadas en producción. El timestamp viaja explícito adentro del valor y no se calcula con `timestamp()`, porque esa función devuelve la hora de EVALUACIÓN y una serie muerta contesta «hace 0 min» — un dead-man construido sobre eso no dispara nunca. Units de usuario cada 6 h con `Persistent=true` (una estación de trabajo se apaga, y sin eso las corridas perdidas no ocurren y nada lo dice) y `SuccessExitStatus=1`, porque «producción diverge» es un resultado válido de una corrida que anduvo perfecto: sin esa línea la unidad quedaría `failed` en cada drift y alguien terminaría deshabilitando la única comparación que existe. **Y EL DEFECTO QUE SÓLO SE VIO CORRIENDO, que es la parte que vale la pena contar.** Las tres alertas se escribieron con la métrica pelada y las tres estaban rotas **en las dos direcciones a la vez**: una serie EMPUJADA se pone rancia ~5 min después de cada empuje y el latido es cada 6 h. Medido en cuatro instantes contra el servidor: a los 58 s presente; a los 308, 508 y 608 s **ausente** del vector instantáneo, mientras `last_over_time(...[7d])` la encontraba en los cuatro. Con eso, `ComparacionRepoServidorSinCorrer` disparaba a los cinco minutos de CADA latido —un falso positivo cada 6 h para siempre, que es cómo se enseña a ignorar un canal (A79)— y las otras dos **no podían dispararse nunca**, porque su `for` de 30 min no llega a cumplirse antes de que la serie se evapore, y `max()` sobre una serie rancia no da 0: no da NADA, y una expresión sin resultado no alerta. **Ninguna lectura del YAML lo mostraba**: las tres expresiones se leen perfectamente bien. Apareció porque se corrió y la alerta estaba disparando con el latido recién empujado. Comprobado el arreglo evaluando las dos expresiones en el mismo instante, con un latido de 344 s: la vieja daba `absent(...) = 1` —habría disparado— y la nueva, vacío. Lo custodia `TestLasAlertasDelLatidoLeenLaSerieConLastOverTime` (sabotaje: volver a la métrica pelada → rojo; cambiar la ventana de 7d a 30d, que es legítimo → verde), y el acoplamiento entre el guion y las alertas lo custodia `TestElLatidoQueEmpujaElVerificadorEsElQueMiranLasAlertas` con tres sabotajes, incluido el del nombre viejo sobreviviendo en un comentario. **2026-09-05 — CERRADO. El timer está habilitado y corriendo en la máquina de gio**, con `Linger=yes` ya puesto. Y no se dio por bueno con «enable»: se disparó la unidad a mano una vez y se miró el resultado —`Result=success`, `ExecMainStatus=0`, la comparación entera en el journal y `✔ latido empujado`— porque «habilitado» y «funciona» son dos cosas y enterarse en la primera corrida programada es tarde. Quedan como mejoras y no como pendientes: (b) un job de CI que no dependa de ninguna máquina de la casa, y (c) que la expectativa de los conteos viaje en el binario.

**A120 CERRADO (2026-09-09) — Las guardas de texto quedan VERDES sobre el defecto que dicen prohibir — DOS CERRADAS el 2026-09-09, quedan las de `despliegue_esquema_test.go`**

Leídas el 2026-09-08, las tres fallan. `TestConstruirNoIntentaCorrerUnBinarioDeOtraPlataforma` queda verde con `"$SALIDA" version` AFUERA del `if` — o sea con A119(2) puesto; A107 endureció su 1ª aserción y dejó a las hermanas de abajo con el defecto que acababa de declarar insuficiente. `TestNingunaSerieDelCerebroCaeEnElDescarteDelScrape` **se desarma entera con un `t.Skip`** ante un reordenamiento de dos claves YAML que Prometheus interpreta igual — y custodia el modo de falla peor que hay (una serie que cae en el descarte no llega, la alerta usa `and on(...)` y NO dispara; ya pasó con `musubi_fleet_device_net_up`). `TestElScriptDeCambioDeAgenteNoDependeDeQuienLoEjecuta` queda verde con un `REM` y se pone roja sobre un guion correcto que documente la decisión: A107 arregló 1 de sus 5 aserciones. **El número que ordena esto**: el árbol declara **383 sabotajes en 88 archivos** y A107 le dio veredicto a 37 — **9,7 %**, y no existe lista ejecutable de los otros 346. **CERRADAS EL 2026-09-09 (`7da94d5`) LAS DOS DEL `.ps1`, y la causa no era la que decía esta fila.** No era sólo que leyeran texto crudo: `TestElAgenteDeWindowsNoCorreComoSystemSinQueAlguienLoPida` anclaba con `strings.Index(ps, "if ($AlArranque)")`, o sea en la PRIMERA ocurrencia. Mientras hubo una sola, la pregunta coincidía con la propiedad; `5183c26` (2026-09-01) insertó otra 162 líneas más arriba y desde entonces el ancla apunta a la línea 143 mientras el `if` que protege está en la 305 — medido: ancla en offset 8394, `-UserId "SYSTEM"` en 17604. **Ocho días con la ÚNICA guarda del repo sobre el registro como SYSTEM apuntando al bloque equivocado**, y comentar el `if` de la 305 —hacer el registro INCONDICIONAL— la dejaba en verde. Se reemplazó por `bloqueQueEncierra`, que camina llaves y pregunta pertenencia; la prueba de que hacía falta la ESTRUCTURA es que las dos guardas anclan a bloques distintos (la del token al `if` de la 143, la de SYSTEM al de la 305). Y se sacó el `t.Skip` que un NO-OP apagaba: sacarle el espacio a `SetAccessRuleProtection($true, $false)` desarmaba la guarda entera con la regla de SYSTEM puesta. Seis sabotajes, uno de ellos verde a propósito (el NO-OP). **`TestElInstaladorDeWindowsEsAsciiConBOM` NO se tocó y es decisión**: lee bytes crudos porque valida codificación, que aplica igual a los comentarios. **LO QUE QUEDA ABIERTO ACÁ** es `TestNingunaSerieDelCerebroCaeEnElDescarteDelScrape` (`despliegue_esquema_test.go:190`), cuyo `t.Skip` es el gemelo del que se sacó y que la sesión `musubi-89` está mirando.

**2026-09-08 · LA DIVERGENCIA DE PRODUCCIÓN QUE ARRASTRABA DESDE EL 6, CERRADA — Y ERA LA ALERTA
DE A116 LA QUE FALTABA.**

`musubi-alerts-flota.yml` estaba desplegado A MEDIAS: **27 de 28**. La que faltaba era
`InventarioDeServiciosIncompleto` — o sea **la alerta que avisa que el inventario de servicios
viene truncado**. A116 cerró ese defecto en el repo el 5-09 y su alarma nunca llegó al servidor,
así que el agujero seguía siendo invisible en producción con el cabo marcado cerrado.

**LA FORENSE ES EXACTA Y VALE COMO MÉTODO.** El archivo del servidor tenía mtime `09-05 18:58`, que
es el minuto de `bf79e64`; `20caf21` (A116) entró a las `20:19` y nunca se copió. O sea: el servidor
estaba **exactamente un commit atrás en ese archivo**, y eso se pudo afirmar sin consultar el
servidor — sólo cruzando el mtime contra `git log --date=format:'%H:%M'`. El `git diff bf79e64 HEAD`
del archivo dio **45 líneas, +1 alerta, 0 borradas**: puramente aditivo, que es lo que hizo barato
decidir desplegarlo.

**CÓMO SE DESPLEGÓ, PORQUE EL MÉTODO ES LA MITAD DEL CABO.** Con `cat > destino` y NO con
`cp`/`scp`/`install`: el archivo vive bind-montado en el contenedor de Prometheus con etiqueta
`container_file_t`, y un archivo NUEVO nace `user_home_t`, que el contenedor no puede leer. Verificado
después: sha idéntico al del repo **y** `ls -Z` seguía dando `container_file_t`.

**Y LA VERIFICACIÓN NO FUE EL `reload`, FUE EL CONTEO.** `deploy/docker/preparar.sh:190` ya lo dejaba
escrito: «Prometheus informa el reload como EXITOSO y se queda con CERO reglas cargadas». Un
`reload → 200` no prueba nada. Se preguntó por el resultado:
`curl -s .../api/v1/rules | grep -c InventarioDeServiciosIncompleto` → **1**.

**POR QUÉ TARDÓ TRES DÍAS EN VERSE — CERRADO EL MISMO DÍA, Y LA CAUSA NO ERA LA QUE PARECÍA.**

Primero acusé a `deploy/docker/preparar.sh:124`, que instala este archivo con `install -m 0644`.
**Era falso y se midió**: existe `poner()` (`:45`) que hace `cat > destino` para los mounts de
ARCHIVO, y el comentario de `:66` explica que `install` es CORRECTO para `rules/` porque es un
mount de DIRECTORIO —un inodo nuevo adentro sí lo ve el contenedor— y el `chcon -R -t
container_file_t "$DEST"` de `:194` repara la etiqueta en la misma corrida. El guion está bien.

La causa real estaba en el INFORME, no en el despliegue. `verificar-despliegue.sh` detectó la
divergencia el 6, el 7 y el 8 —o sea que la parte automática funcionó— pero decía «desplegado A
MEDIAS: faltan 1 de 28» **sin el nombre**. El nombre lo imprimían cinco
`printf '%s\n' "$x" | sed 's/^/      falta: /'`, y bajo systemd eso NO LLEGA: journald resuelve la
unidad de cada línea leyendo `/proc/<pid>/cgroup` al recibirla, y `sed` —proceso de pipeline que
vive milisegundos— ya murió. Medido: **0 líneas de detalle con `journalctl -u` contra 42 sin
`-u`**, y los metadatos de una de ellas dan `_COMM=sed` con `_SYSTEMD_UNIT`, `_SYSTEMD_USER_UNIT` y
`_SYSTEMD_CGROUP` **los tres ausentes**. Sobrevive `SYSLOG_IDENTIFIER` porque va en el fd del
stream y no se resuelve desde `/proc`.

**El titular llegaba y lo accionable no.** El unit file documenta `journalctl --user -u
musubi-comparar.service` como LA forma de leer esto, así que para saber QUÉ regla faltaba había que
volver a correr el guion A MANO — el paso manual que A115 existe para eliminar. La detección
automática funcionaba y era inútil.

Arreglado con `detalle()`, que imprime con `printf` —un BUILTIN, o sea que escribe bash, que vive
toda la corrida—. Verificado con las dos formas en LA MISMA unidad transitoria y la misma corrida:
con `-u` aparece sólo la del builtin; sin `-u`, las dos. La guarda es
`TestElDetalleDelInformeLoEscribeLaShellYNoUnProcesoEfimero`, y es de la CLASE: prohíbe cualquier
pipeline a nivel de sentencia hacia un filtro externo en los dos guiones que corren bajo la unidad
—porque si su stdout no se captura con `$(...)`, va al journal—, además de exigir que los prefijos
de detalle salgan por `detalle`. Tres sabotajes en rojo.

**LA LECCIÓN: «lo detecta pero no se arregla solo» era el diagnóstico equivocado.** Se arreglaba a
mano porque el informe automático no alcanzaba para actuar, no porque faltara automatizar el
arreglo. Un informe al que hay que re-correr para entenderlo no es un informe automático.


**2026-09-05 · AUDITORÍA DE SABOTAJES DECLARADOS, CERRADA: 73 corridos entre dos sesiones, 8 cabos
reales — y el auditor se equivocó tanto como el código.**

Reparto: **27 guardas de Go** (acá) y **46 sobre archivos no-Go** —`.sh`, `.yml`, `.cmd`, `.md`—
(`musubi-81`). Resultado combinado: **8 cabos reales** (A105, A106, los cuatro de A107, A108, y el
cableado del llavero del agente) y el resto verificadas.

**LOS 27 DE GO**: 19 verificadas en rojo con mensajes distintos —incluidas las dos de autorización,
que son las que más importan: «FUGA: alguien con el id de una sesión AJENA pudo hablarle» y «la
intrusa recibió 200; esperaba 410»—, **1 cabo real** (el cableado del `if cred.Rechazado()`), 2
saltadas por ambigüedad mecánica, y **1 que sigue sin compilar** con cualquier neutralización que
probé. Los 12 «no compila» de la primera pasada eran **mi interpretación**, no el código: reemplazar
la condición por `false` en vez de borrar la línea convirtió 8 en rojos, y los otros pedían un
reemplazo diseñado a mano.

**EL PATRÓN ÚNICO DE LOS 7 NO-GO, que vale más que los siete arreglos**: la guarda pregunta si un
TEXTO está, y el texto está donde no decide nada. Un archivo de despliegue tiene tres clases de texto
—lo que se ejecuta, lo que se le dice al humano, y lo que se comenta— y sólo la primera cambia el
comportamiento. Cuatro variantes: **el comentario** (4 de 7; una era un comentario que decía «esta
guarda se arregló para no dejarse satisfacer por un comentario»), **el mensaje de error** (los tres
tokens en la misma línea no alcanzan si el mensaje los repite), **el prefijo** (`"atendidas":
len(PUERTOS)` lo satisface `len(PUERTOS) - len(caidos)`, que significa lo contrario) y **el vecino**
(tres cadenas sueltas pueden vivir en tres bloques distintos). Y la trampa **se agrava sola**: cuanto
mejor documentado el arreglo, más lugares donde la cadena aparece sin decidir nada. Este repo
documenta muy bien.

**EL AUDITOR SE EQUIVOCA TANTO COMO EL CÓDIGO, Y EN LA MISMA DIRECCIÓN.** En las dos auditorías,
**uno de cada dos «verdes» intermedios era un error del auditor**. Los míos, nombrados: renombré un
campo a `no_puedo_ver_renombrado` —que CONTIENE `no_puedo_ver`, así que la guarda con `Contains`
siguió verde con razón: el prefijo, que el par había nombrado una hora antes y yo repetí—; y saqué
`AND device_id = ?` de un UPDATE cuando el sabotaje declarado eran DOS cambios juntos, que aplicados
de verdad sí la ponen en rojo. Los del par: un ancla en un archivo que la guarda no lee, un comentario
que la guarda descarta a propósito, un `poner` con un segundo escritor más abajo, y un nombre de test
TRUNCADO por su extractor —que lo cazó el control de «cero pruebas seleccionadas»—.

**La regla que queda: ningún verde se registra como cabo sin que otro lo lea.** Ahora con número.

**Y UNA GUARDA QUE NO SE CONSTRUYÓ, a propósito.** Iba a exigir que toda prueba que lea `deploy/`
filtre comentarios (el helper `codigoDe`). Antes de escribirla revisé cómo el par había arreglado
A106 y era **posicional** —mirar sólo lo anterior a `volver_atras`—, no filtrar comentarios. La
propiedad no es «filtra comentarios», es «mira sólo lo que decide», y tiene al menos tres
implementaciones legítimas: filtrar comentarios, truncar posicionalmente, y parsear estructuralmente
(`yaml.Unmarshal`). Una guarda que exija UNA habría marcado como defectuoso un arreglo correcto — la
falla 7 que se acababa de agregar a la herramienta, cometida por quien la agregó. **No es mecanizable
como guarda, y ése es el hallazgo**: sirve como heurística para elegir qué LEER, no para exigir.


**2026-09-05 · LA SÉPTIMA FORMA: «LA GUARDA VE AL REVÉS», y la dirección que ningún sabotaje puede probar.**

La encontró la otra sesión en A105 y es una categoría que no teníamos: una guarda que **premia el
defecto y castiga el arreglo**. El patrón de `TestLosJobsVigiladosSonLosQueElRepoDeclara` aceptaba
`"?` —comillas dobles o nada— así que un `- job_name: 'altura-db'`, que es YAML válido y el estilo de
media documentación de Prometheus, era INVISIBLE. Medido en las dos direcciones:

- declararlo con comillas simples y **no** sumarlo a la alerta → **VERDE**, o sea el agujero exacto
  que la guarda existe para tapar, entrando por la puerta que no mira;
- declararlo con comillas simples **y** sumarlo, o sea hacer lo correcto → **ROJO**, con un mensaje
  que manda a sacar la línea buena.

**ES PEOR QUE NO MIRAR**, y lo importante para el método es que **un sabotaje no la puede detectar**:
un sabotaje pregunta «¿se pone roja cuando rompo algo?», y una guarda invertida contesta bien a eso.
La pregunta que la caza es la simétrica: **«¿se queda VERDE cuando hago lo correcto?»**.

Por eso `deploy/pruebas/sabotaje.sh` acepta ahora un QUINTO argumento opcional: un comando que aplica
un cambio **correcto**, que se corre en su propia ronda después del sabotaje. Si la guarda se pone en
rojo con él, es la falla 7 y el guion lo nombra así. Y cuando no se le pasa, **lo dice**: «no se probó
la otra dirección», con la pista de cuándo conviene —valores con formas legítimas alternativas:
comillas simples en YAML, un nombre con caracteres raros, un alias—.

Se validó contra el arreglo del par, que es el caso que la capacidad existe para cubrir: sabotaje
(job con comillas simples sin vigilar) → **rojo, nombrando el job**; arreglo (el mismo job con
comillas simples, sumado a la alerta) → **verde**. Las dos direcciones sobre una guarda con respuesta
conocida, que es la forma de probar un verificador sin que la respuesta salga de él.

**Y UNA LECCIÓN DE LA OTRA SESIÓN QUE VALE PARA CUALQUIER GUARDA DE FORMATO**: al arreglar el patrón,
su sabotaje siguiente salió rojo **por el motivo equivocado** —una clase `[A-Za-z0-9_.-]+` leyó
`un.job.raro@2` cortado en el `@`, y el control de conteo no lo vio porque un nombre truncado sigue
contando como uno—. La formulación: **describir con una clase de caracteres qué puede tener un valor
se queda corto en silencio; leer hasta el fin de línea no puede quedarse corto.**


**2026-09-05 · LA PRIMERA AUDITORÍA CON `sabotaje.sh` ENCONTRÓ UNO REAL, y era el mismo defecto del
día en código anterior.**

Inventario: **2.751 pruebas, 679 con sabotaje declarado (24 %)** — `internal/fleet` 76 %,
`internal/mcp` 40 %, `cmd/musubi` 25 %, `internal/memory` 7 %. De los 679, **650 tienen una frase**,
**291 nombran un literal entre backticks** y **41 son mecánicamente aplicables** (el literal está una
vez en un solo archivo de producción del paquete). De esos, 27 con verbo inequívoco.

Resultado de los 27: **11 en rojo** (la guarda sirve), **12 «no compila»** con mi interpretación
mecánica —que dice más de mi interpretación que del código—, **2 saltados** y **2 verdes**. De los dos
verdes, uno era falso positivo del auditor: la frase decía «cambiarlo POR `/IM`», o sea que el literal
era el DESTINO del sabotaje y no algo que sacar.

**EL REAL**: `TestTrasUnCorteElAgenteSeRecuperaConElOtroTokenDelLlavero` declara dos sabotajes —«hacer
que `Rechazado` devuelva siempre false», que sí la rompe, y «quitar el `if cred.Rechazado()` del case
`res.revocado` del bucle», que **NO**—. Esa prueba ejercita `Rechazado()` DIRECTO y nunca el bucle, así
que neutralizar el `if` del llamador la deja en verde. **Es exactamente el defecto que apareció el
mismo día en el arreglo térmico**: la prueba mide la función y el doc promete que romper su CABLEADO la
pone en rojo. La forma se repite porque es cómoda — probar una función pura es fácil, probar que
alguien la llama es trabajo.

Lo que se perdía: ese `if` rescata a la máquina que se cortó justo después de que el cerebro promoviera
la rotación —el token viejo ya murió y el nuevo está en disco sin estrenar—. Sin él, ese caso es un 401
eterno y una visita a la máquina; y en `davantis-1`, con 16 apagones en 11 días, no es teórico. Ahora
`TestElBucleProbaraElOtroTokenAntesDeDarseDeBaja` ejercita el bucle y exige que presente LOS DOS tokens
antes de rendirse.

**TRES DEFECTOS DE LAS HERRAMIENTAS, todos encontrados usándolas:**
- Mi driver de auditoría devolvió **25 veredictos que eran todos su propio bug de comillas** —el
  literal interpolado en un one-liner de shell—, formateados en una tabla prolija con el nombre del
  test al lado. O sea con la forma exacta de un resultado. Lo salvó imprimir caso por caso en vez del
  agregado. Ahora el literal viaja por ARCHIVO y no toca el shell nunca.
- `sabotaje.sh` restauraba el CONTENIDO y no el MODO: `cp` sobre un archivo que existe conserva los
  permisos del destino, así que un sabotaje que reemplaza el archivo lo dejaba en 644 y el `restaurar`
  no lo devolvía. **Le rompió una corrida a gio** con «Permission denied» sobre
  `matar-zombis-agente.sh`, y la pista era peor que el error: `git status` marcaba `M` sin que
  `git diff` mostrara nada, porque git guarda el modo. Lo encontró y arregló la otra sesión (`4536853`).
- Mi propia prueba nueva salió INESTABLE: dejaba el bucle latiendo contra un `httptest.Server` que el
  `defer` cerraba al salir. Pasaba casi siempre. **Lo cazó el control de `sabotaje.sh`, no yo**, en la
  primera corrida después de escribirla. Se volvió determinista haciendo que los dos tokens den 401 —el
  estado real de una revocación— con lo que el bucle se da de baja solo.

**Y LA SÉPTIMA FORMA, que es la que queda abierta como método**: el verificador del verificador también
miente con la forma correcta. Lo más cerca que llegamos de contestarla lo hizo la otra sesión: pasó por
la herramienta sus nueve guardas **con respuesta ya conocida** —verificadas a mano antes— y las nueve
dieron rojo con una primera línea distinta cada una. Un verificador se prueba contra casos cuya
respuesta no sale de él.

Falta la familia no-Go —46 guardas de `grep` sobre `.sh`, `.yml`, `.cmd` y `.md`, que es la del PEOR
historial del día: las tres veces que un texto satisfizo una guarda sin que la cautela existiera
(comentario, comentario, string de error) fueron de ésas—. La toma la otra sesión.


**2026-09-05 · `deploy/pruebas/sabotaje.sh` — la disciplina de los sabotajes, mecanizada, porque
declaré SEIS que no funcionaban en un día.**

Este repo pide que toda guarda tenga un sabotaje que la ponga en rojo y que el sabotaje COMPILE. La
disciplina es correcta y aplicarla a mano falló de seis formas distintas, todas medidas ese día — y
las seis tienen la misma forma que el resto de los defectos del track: **una señal con la forma de la
respuesta, contestando otra pregunta**.

1. **La guarda no mira el camino que el sabotaje toca.** Deshacer el arreglo térmico entero dejaba la
   prueba en verde: ejercitaba la función directo y nunca a su llamador.
2. **La guarda se satisface con un TEXTO.** Un regex de `ConsentimientoEfectivo\(` lo contentaba un
   COMENTARIO, así que borrar el `switch` entero no rompía nada. Pasó **tres veces** en el día:
   comentario, comentario, y el string de un mensaje de error (esa tercera la encontró la otra sesión
   sobre su propio trabajo). Se arregla mirando estructura y no texto — `go/ast` del lado de Go, un
   helper `codigoDe` del lado de shell.
3. **La guarda mira un vecino.** Buscar `on(project, device)` en todo el texto anterior a la métrica
   lo satisfacía el `on(...)` de OTRA cláusula.
4. **La guarda deja de mirar.** Una línea en blanco le daba la tabla por terminada, y todo lo que
   venía después quedaba sin revisar, en verde.
5. **El rojo era un build roto.** Con el paquete sin compilar `go test` sale distinto de cero pase lo
   que pase, así que «el sabotaje funcionó» y «el árbol no compila» se leen igual. Lo midió la otra
   sesión: corrió ocho sabotajes con el build roto (por trabajo mío en vuelo) y tres dieron falso rojo.
6. **Dos sabotajes distintos fallaban con el MISMO mensaje** y se contaron como dos. Eran uno mal
   medido, y lo único que lo mostró fue el control SIN sabotaje.

**LO QUE EL GUION EXIGE, una cosa por cada falla:** control sin sabotaje que PASE (6) y que seleccione
al menos una prueba (el falso verde de A100); que compile antes y después (5); que el archivo de
verdad CAMBIE —si el patrón ya no matcha, el rojo sería de otra cosa—; `--- FAIL: <nombre>` y no un
exit code (5); y **la primera línea de cada fallo IMPRESA** (6), que es lo que distingue dos
sabotajes de uno contado dos veces. Restaura con `trap`, porque un sabotaje que queda puesto es peor
que no haberlo corrido.

Probado contra sus seis modos: uno que funciona, uno que no (el del tipo truncado, que declaré mal),
patrón vacío, build roto, sabotaje que no cambia nada, y control ya en rojo. Y escribiéndolo cometí
uno más, que quedó anotado adentro: los backticks de un `echo` entre comillas dobles se EJECUTAN, así
que el mensaje del build roto salía con la salida de `go test` incrustada en el medio — justo en el
momento en que hay que leerlo con atención.

**La regla que queda, con el agregado de la otra sesión:** el verde de una guarda nueva no distingue
«no hay defecto» de «no estoy mirando», y el rojo no distingue «la guarda funcionó» de «rompí el
build». No escribir la consecuencia que se ESPERA: escribir la que salió.


**2026-09-05 · CERRADO — la fila del plano de acceso tiene tres escalones, el código la cumple entera y nada la sostenía.**

Salió de leer de a pares los comentarios que argumentan un ORDEN, que es el instrumento que apareció
persiguiendo A101. `methods_pantalla.go:85` y `methods_shell.go:72` dicen lo MISMO con todas las
letras —«EL VETO DEL DUEÑO VA SOLO Y VA PRIMERO»— y `methods_pantalla.go:144` argumenta el lugar de
los cuatro ojos con dos consecuencias de dominio. Lo que llamó la atención no fue el código: fue que
tres comentarios distintos se tomen el trabajo de argumentar un orden.

**LA FILA ES: veto del dueño → cuatro ojos → `pide`/`avisa`.** Cada escalón molesta a más gente que
el anterior, y el orden es el que gasta el tiempo de la menor cantidad de personas posible:

- el veto va solo y primero porque `prohibido` **no necesita a nadie** para decidir;
- los cuatro ojos antes del aviso, porque si no la persona sentada recibe «alguien está por entrar»
  y no entra nadie durante media hora — **un aviso de algo que no pasó enseña a ignorar los avisos**;
- los cuatro ojos antes del `pide`, porque si no **se le gasta el «sí» a esa persona en una sesión
  que puede no abrirse nunca: un permiso que se concede y se tira**. Y la próxima vez que se le
  pregunte, ya aprendió que contestar no sirve.

Ese último argumento es el mejor del día y no es técnico: es sobre **qué le enseña el sistema a la
persona**. Ninguna guarda lo encuentra; sólo se ve leyendo por qué alguien eligió un orden.

Se agregaron las DOS guardas que faltaban de las tres, cada una con su control positivo separado
—sin ellos pasarían igual contra la feature entera apagada— y los sabotajes corridos antes de
creerle al verde: `5ef31c5` (veto antes de cuatro ojos) y `8058369` (cuatro ojos antes del `pide`).
De paso quedó verificado que **exec NO separa el veto y está bien**: los cuatro ojos aplican sólo a
`shell` y `screen`, así que ahí no hay nada que ordenar antes.

**NO QUEDA CABO ABIERTO, y la pregunta se planteó**: al invertir el orden, quien pide una shell sobre
una máquina en `prohibido` recibe **«esperando aprobación» en vez de «prohibido»** —la puerta
contesta y retorna antes de que corra el chequeo de consentimiento—, o sea que se le dice a alguien
que espere algo que no va a pasar nunca. Eso NO es un cabo: es la consecuencia de una inversión que
hoy no existe y que ya no se puede introducir en silencio. Lo que sí era un hueco es que nada de esto
estuviera registrado, y eso es lo que arregla esta entrada.

**Y una corrección de método**: mi propio comentario predijo que el síntoma de invertir sería «una
fila de aprobación pendiente». El sabotaje mostró otro —que la llamada deja de dar error— y las dos
aserciones se quedaron porque cubren inversiones DISTINTAS. El comentario dice lo medido, no lo que
esperaba.


**2026-09-05 · CERRADO — un archivo de secreto con dos líneas no da 401: hace que el pedido no salga.**

Salió de verificar la contradicción de precedencia que otra sesión dejó en **A101**, y es un defecto
distinto y del lado del código. `config.SecretoDeEnv` hacía `TrimSpace` del archivo entero, que saca
el `\n` del final y nada más. Con DOS líneas no vacías el secreto vuelve con un salto de línea
ADENTRO. Medido:

    SecretoDeEnv -> "tokenNUEVO\ntokenVIEJO"
    net/http     -> invalid header field value for "Authorization"

**No es un 401: el cliente se niega a mandar el pedido**, y el error apunta a la biblioteca HTTP —el
único lugar donde la causa NO está—. Sin nombrar el archivo, ni la variable, ni el salto de línea. Y
este mismo par de variables ya costó cuatro intentos de diagnóstico el 2026-08-31 con el YAML, el
hash, la ruta, el proceso y la recarga TODOS verificados correctos: la causa estaba en el shell, que
era el único lugar donde nadie miró porque nada apuntaba ahí.

Ahora se rechaza acá, con la variable, la ruta, el conteo de líneas y qué hacer — y **sin filtrar el
secreto en el mensaje**, que la prueba también custodia.

**SE RECHAZA Y NO SE ADIVINA LA PRIMERA LÍNEA, a propósito.** Acá no hay formato multi-token. El que
sí existe —lista de tokens, el más VIEJO primero, porque se apendea— es del token
de DISPOSITIVO (`MUSUBI_DEVICE_TOKEN_FILE`, en `cmd/musubi/agent_token.go`), que es OTRA variable.
Quedarse con la primera línea inventaría ese formato para un camino que no lo tiene, y elegiría en
silencio entre dos credenciales cuando lo honesto es decir que no se sabe cuál se quiso poner.

**Y UNA CORRECCIÓN A MI PROPIO ANÁLISIS, que vale más que el arreglo**: al mirarlo dije que era «el
mismo binario resolviendo el mismo par en órdenes opuestos». **Era falso.** Son secretos DISTINTOS
—`MUSUBI_DEVICE_TOKEN[_FILE]` para el agente y `MUSUBI_TOKEN[_FILE]` para el operador— así que
ninguna variable se resuelve de dos formas. La contradicción es de CONVENCIÓN, que es exactamente
como la había planteado la otra sesión, y mi «sharpening» la empeoraba. Queda escrito porque el error
tiene forma de mejora: agregarle precisión a un hallazgo ajeno es donde más fácil se le agrega una
falsedad.


**2026-09-05 · A100 CERRADO EN EL MISMO ACTO — una prueba que no compila no falla, y `go test` contesta `ok`.**

Encontrado por otra sesión sobre su propio trabajo: escribió cinco pruebas del actualizador del
agente en `despliegue_agente_windows_test.go`, y **un archivo terminado en `_windows_test.go` lleva
restricción de build IMPLÍCITA por GOOS**, sin ninguna línea `//go:build`. En Linux no compila.
`go test` dijo `ok`, `go vet` pasó, y las cinco pruebas **no existían** — sólo aparecieron
preguntando `go list -f '{{.IgnoredGoFiles}}'`.

**Demostrado de nuevo acá al escribir la guarda**: un archivo con una sola prueba que hace
`t.Fatal` incondicional, y `go test -run` de esa prueba contesta `ok ... [no tests to run]`.

«¿Pasan las pruebas?» y «¿existen las pruebas?» son preguntas distintas, y `ok` contesta las dos
igual. Es doblemente traicionero al nombrar una prueba SOBRE algo de Windows, que es justo cuando
uno quiere esa palabra en el nombre. Vale igual para `_linux`, `_darwin`, `_amd64`, `_arm64` y
cualquier GOOS/GOARCH pegado antes del `_test.go`.

**EL REPO YA CONOCÍA LA MITAD DE ESTO Y LE FALTABA LA PEOR.** `internal/fleet/tempwindows.go` se
llama así —y no `colector_windows.go`— exactamente para no quedar detrás del tag, y su comentario
dice que era «la tercera vez que un símbolo detrás de `//go:build windows` deja sin verificar al
paquete entero». Pero eso es para el CÓDIGO. Para las PRUEBAS es peor: un símbolo que no compila lo
denuncia el compilador en algún lado; una prueba que no compila **no denuncia nada**, porque su
ausencia se ve idéntica a su éxito.

Se barrió el repo entero y no había ningún otro caso: `colector_linux_test.go` sí compila acá, y las
cuatro pruebas detrás de tags explícitos están bien —`race` lo define `go test -race`, `treesitter`
lo enciende el job de polyglot, y `sonda_diseno_test.go` está afuera **a propósito** y con su motivo
escrito en su propia cabecera («es un instrumento y no una compuerta»; CI no puede depender de la red
ni de una credencial).

**La guarda que queda vale más que el hallazgo**, y es una regla sola: ninguna prueba puede quedar
excluida en linux/amd64 sin tags, que es donde corre CI. Cubre de un saque los dos caminos —el
sufijo implícito del nombre y un `//go:build` explícito— porque los dos terminan en lo mismo: código
de prueba que en CI no existe. Evalúa las restricciones con `go/build/constraint`, no con un regex,
y las exenciones llevan su motivo. Tres sabotajes verificados, incluido reproducir el accidente
original.

**La regla de método que dejó, y es la tercera del día:** cuando escribís una guarda, **corré su
sabotaje ANTES de creerle al verde** — el verde de una guarda nueva no distingue «no hay defecto» de
«no estoy mirando». Hoy costó cuatro veces: el sabotaje térmico que salió verde, el `on(project,
device)` que se satisfacía con el `on` de otra cláusula, el regex del eje que un COMENTARIO
contentaba, y la guarda de la tabla que se apagaba en la primera línea en blanco.


**2026-09-05 · A97 CERRADO EN EL MISMO ACTO — la ventana de mantenimiento no callaba su caso de portada.**

`musubi_fleet_maintenance` se describe a sí misma con este ejemplo como su razón de ser: «**sin
esto, un reinicio planificado dispara `servicio_caido`**». Un reinicio planificado es el motivo más
común para declarar una ventana. Y **`MaquinaCaida` no miraba la serie**, así que disparaba a los
cinco minutos igual: la ventana no hacía lo que su propio texto promete, precisamente en el caso con
el que se explica.

Medido sobre las 23 alertas del archivo: **18 llevaban la guarda y 5 no**, y la vecina de la misma
familia —`MaquinaLateSinMedir`— sí la lleva. La intención nunca estuvo en duda; se había aplicado de
a pedazos. Tres de las cinco correspondían: `MaquinaCaida`, `AgenteCaidoConMaquinaViva` (actualizar
un agente ES mantenimiento, y el agente para mientras la máquina sigue en la red — que es
literalmente la condición de esa regla; el 2026-09-05 se actualizaron dos agentes en Windows y esto
era lo que iba a sonar) y `MaquinaSinInventario` (un agente recién instalado late antes de haber
enumerado nada). Las otras dos no: `FlotaSinTelemetria` es global y sin etiqueta `device`, y las
tres de políticas cuentan el motor y no una máquina — ahí la ventana ya corta la causa un nivel
antes, porque las políticas no actúan.

**Lo que queda como guarda es más importante que las tres líneas**: `TestTodaAlertaDeUnaMaquinaRespetaLaVentanaDeMantenimiento`
exige que toda alerta nueva lleve la guarda **o esté en una lista de excepciones con su motivo
escrito**, y falla también al revés —una excepción sobre una alerta que ya la tiene, o sobre una que
ya no existe—. Sin eso, la regla 26 se agrega sin la línea y se descubre de madrugada, que es cómo
se aprende a no declarar ventanas.

**Y una honestidad que vale más que el arreglo**: la primera versión de la segunda prueba —la que
exige `on(project, device)` en el operando— **pasaba en verde con la guarda escrita mal**. Buscaba
el `on(...)` en todo el texto anterior a la métrica, y en `MaquinaCaida` ese texto ya tenía uno, el
de la cláusula de `musubi_fleet_net_up`. Lo destapó correr el sabotaje y ver `ok`. Es la misma forma
que este cabo: una prueba que afirma cubrir lo que no cubre. Quedó escrito dentro de la prueba, no
borrado.

Sale de aplicar sistemáticamente la pregunta que dejaron los cinco casos del día: **no «¿esto está
mal?» sino «¿quién más hace esto, y tiene la misma guarda?»**. Cuatro ejes se revisaron y salieron
limpios (`-trimpath` en los dos productores de artefactos, la REGLA DE LOS PARES en los tres
colectores, el eje de consentimiento contra la telemetría —que su documentación acota a los tres
caminos de acceso, no a la medición— y `Muestra.Valida()`, que el llamador aplica a los dos tiers).
El quinto fue éste.


**2026-09-05 · A86 CERRADO — `pide` sobre un `exec` se endurece a prohibido. Decisión de gio.**

Era la tercera celda de la familia de A83/A85: `AvisaAlUsuario()` es true para `pide` —preguntar es
avisar y algo más— así que `aplicarConsentimientoDeExec` caía en su rama de `avisa`, encolaba el
aviso estrangulado y **ejecutaba igual**. La persona sentada enfrente recibía una notificación QUE
NO PODÍA CONTESTAR con el comando ya corrido, y el grado promete lo contrario con todas las letras.

La fila no se arregló cuando se abrió, y a propósito: las dos salidas eran de POLÍTICA y no de
código, con costos reales de los dos lados. Se eligió **endurecer**, y las razones quedan escritas
porque el costo es real y alguien lo va a sentir:

- **Endurecer no inventa comportamiento.** Es exactamente la regla que el dominio ya aplica cuando
  no hay a quién preguntarle (`AplicarACapacidadDePreguntar` convierte `pide` en `prohibido` si la
  máquina no sabe notificar). Acá la máquina SÍ sabe preguntar, pero el camino de exec no tiene
  dónde esperar la respuesta; el efecto para quien escribió `pide` es el mismo y su intención se
  cumple.
- **Los dos errores no cuestan igual.** Bloquear de más SE NOTA —el auto-heal deja de actuar y
  alguien lo ve—; ejecutar sin preguntar no se nota nunca. Un grado que promete permiso y no lo pide
  es la forma de falla que este eje entero viene a cerrar.
- **Preguntar por comando** cumplía el grado al pie de la letra y metía un diálogo de hasta minuto y
  medio en el camino de UNA orden. Un exec viene en ráfagas —es la misma razón por la que A75 le
  puso estrangulador al aviso— así que con auto-heal alguien recibe decenas de prompts y aprende a
  apretar «permitir» sin leer, que es peor que no preguntar.

**LO QUE SE PAGA, DICHO ACÁ PARA QUE NADIE LO DESCUBRA DESPLEGANDO**: una máquina en `pide` deja de
recibir auto-heal por `exec`. La salida no está en el código sino en la máquina — su dueño la baja a
`avisa`, que es una decisión explícita y queda registrada.

**LA ASIMETRÍA CON SHELL ES DELIBERADA**: `shell` en `pide` PREGUNTA y espera (A85) porque abre una
SESIÓN, que tiene dónde esperar; `exec` es una orden suelta y no. Esa línea la custodia la celda
`exec/pide` de `TestElEjeDeConsentimientoEsUnaMatrizDeCaminosPorGrados`, que antes afirmaba el
comportamiento viejo —lo dejaba MEDIDO en vez de supuesto— y ahora afirma el nuevo. Si algún día
exec aprende a esperar, la celda cambia a `pregunta: true` y el cambio se ve ahí antes que en
producción. **Sabotaje verificado**: quitar la rama de `PideAprobacion()` compila y pone en rojo esa
celda y sólo esa.

**Y SE ACTUALIZARON LAS DOS SUPERFICIES QUE LO DESCRIBÍAN MAL**, que es donde este cambio se lee sin
mirar el código: la descripción de `musubi_fleet_consent` (que enumeraba el comportamiento de exec
sin nombrar `pide`) y el punto del `docs/Threat_Model.md`, que quedó vencido por SEGUNDA vez en dos
días —lo había corregido A85 el 04-09 y A86 lo volvió a mover—. Del texto viejo se conservó la
lección de forma, que sigue valiendo aunque su contenido ya no: una guarda que recorría los tres
caminos daba tranquilidad por haber generalizado, pero fijaba `avisa` en las tres filas y nunca
probaba `pide` — generalizaba sobre una dimensión de dos, y media matriz se siente igual de completa
que la matriz.


**2026-09-05 · A2 CERRADO — la temperatura en Windows, y la predicción de la propia fila era falsa.**

El código se escribió el mismo día; lo que faltaba, y la fila lo decía con todas las letras, era
«correrlo en una Windows real», y eso «se cobra al actualizar el AGENTE, no al redesplegar el
cerebro». Se actualizó el agente de `gio` a `0.130.0-flota.5acac06` y se midió.

**FUNCIONA, Y LA PREDICCIÓN DE LA FILA NO.** A2 decía: «la mayoría de los escritorios NO publican
`MSAcpi_ThermalZoneTemperature` —el firmware la expone sólo si el fabricante quiso—, así que el
resultado esperado es `nil`». En `gio` es falso: la clase existe, devuelve
`ACPI\ThermalZone\TZ00_0 CurrentTemperature=3010`, y el agente publica **27,85 °C** —que es
exactamente `3010/10 − 273,15`—. Seis puntos seguidos en Prometheus, todos iguales, en una máquina
ociosa. La serie pasó de **1 de 4 máquinas a 2 de 4**.

**LA VERIFICACIÓN NO SE HIZO CON LA MISMA FUENTE QUE MIDE**, que es lo que la habría vuelto
decorativa: el valor del agente se comparó contra una consulta a WMI hecha por separado en esa
misma máquina. Coinciden al decikelvin.

**Y hubo un susto que la propia fila explica.** La primera lectura dio `temp_c: null` y parecía un
arreglo que no arreglaba. No lo era: el diseño devuelve `nil` ENTRE lecturas —la zona térmica se
lee cada 2 min y el latido va cada 30 s, así que 3 de cada 4 muestras van vacías a propósito—, y
`devices.last_sample` guarda sólo la última. La superficie correcta es Prometheus, que conserva la
serie; leer la tabla cruda mide otra cosa. Es el mismo error que cometí ese día contando servicios
`fallado` en la tabla en vez de en el exportador.

Lo que esto destraba es **la mitad** de la rama térmica de A79. La otra mitad sigue trabada en
`davantis-1`, que es la máquina que tiene los quince apagones y la única cuyo agente no se puede
actualizar por el canal (A31).


**2026-09-04 · A87 CERRADO — el redespliegue creaba dos archivos por corrida y no borraba ninguno,
y su propio aviso decía «borralos cuando estés seguro».**

Salió de cerrar A81: los cuatro respaldos que conservaban el secreto incluían dos
`pre-redespliegue-*.db`, y ésos no matchean el `find` de la purga de `musubi-backup`, que nombra
`memory.db.*` y `principals.yaml.*`. Al buscarlo apareció el gemelo que el cabo no nombraba:
`redesplegar-cerebro.sh` también aparta el binario viejo en `/usr/local/bin/musubi.antes-de-$SELLO`
y **tampoco lo borraba nadie**. Medido antes del arreglo: **33 snapshots (4,8 GB de 7,2) y 26
binarios (833 MB)**, el más viejo del 28-08, al lado de respaldos con 14 días de retención.

La causa no estaba en el guión que limpia sino en el que CREA: decía «borralos recién cuando estés
seguro», que es un paso a mano, y un paso a mano no se hace — no se hizo 33 veces. **Y no es sólo
disco**: un secreto que la retención debería haber vencido sobrevive ahí indefinidamente, que es
exactamente lo que dejó a A81 con dos archivos que ninguna retención habría barrido.

La poda va AL FINAL y nunca antes —mientras el despliegue corre, esos archivos SON la vuelta
atrás—, retención de 5 con `REDESPLIEGUE_RETENER`, y **ordena por NOMBRE y no por fecha**: `cp -a`
preserva el mtime del origen, así que dos binarios apartados en corridas distintas de la MISMA
versión comparten fecha (medido: `musubi.antes-de-20260830-103806` y `...-110348` dicen los dos
`10:28:24`, y con `ls -t` el desempate borra cualquiera de los dos).

La prueba EJERCITA la función real en vez de leerla: `deploy/pruebas/poda-puntos-de-retorno.sh` la
extrae del archivo con `sed` y la corre contra archivos de verdad, invocada desde
`TestLaPodaDePuntosDeRetornoHaceLoQueDice`. Una guarda de texto habría dicho que la línea del
`sort` está, no que la poda haga lo que dice — y nombre-vs-fecha es justo donde las dos se separan.

**Tres sabotajes, los tres COMPILAN y los tres la ponen en rojo.** Uno enseñó algo no previsto: con
el orden por fecha, el punto de retorno de la corrida ACTUAL caía en la lista de borrado, y lo salvó
la guarda del `$actual` — que así se ganó el lugar en vez de quedar «por las dudas». El tercero
—agregar un tercer artefacto con `$SELLO` sin su poda— lo caza
`TestTodoArtefactoPorCorridaDelRedespliegueSePoda`, que es la forma de A76 acá: obliga a decidir en
vez de acumular en silencio.

**CORRIÓ EN PRODUCCIÓN el 2026-09-04 a las 14:09:30** (nueve segundos después de sacar el punto de
retorno de las 14:09:21), con el guión byte a byte idéntico al del repo (sha `abf9b5ad`). Dejó **5
snapshots y 5 binarios**: el directorio de respaldos bajó de 7,2 GB a 3,2 GB y los binarios de 833
MB a 166 MB. Los dos directorios quedaron con mtime del mismo segundo, que son las dos llamadas
seguidas. *El disco total sólo bajó 1 GB neto (39 → 38 GB usados) porque en la misma ventana creció
otra cosa; no se midió qué, y no se afirma.* Queda afuera `pre-flota-20260827-101917.db`, que no lo
crea ningún guión vivo: es un resto suelto, no un goteo.


**2026-09-04 · A81 CERRADO — el secreto no estaba donde la fila decía, y la fila nunca nombró
dónde sí estaba.**

Esta fila prometía «un `UPDATE` de UNA línea» sobre la base viva. Cuando se fue a correr, la base
viva **ya estaba limpia**: 0 filas en claro, y la contraseña —16 caracteres— sin aparecer en
ninguna de las 39 tablas. La había tapado alguien a mano el 03-09, entre las 08:49 y las 15:22
(lo acotan dos snapshots consecutivos, uno sucio y el siguiente limpio), y no cerró el cabo. Se
supo por la SERIALIZACIÓN: el `argv` guardado tenía los espacios de `json.dumps` de Python, y
`json.Marshal` de Go no los produce nunca. Un arreglo correcto que no deja rastro en el registro
es indistinguible de uno que no se hizo.

**Lo que faltaba no era la base: eran las copias.** La fila existió en claro desde el 02-09 04:32,
y cuatro snapshots la conservaban —dos `memory.db.*` diarios y dos `pre-redespliegue-*.db`—. Es la
forma de siempre, N caminos y N-1 arreglados, sólo que acá los N-1 eran respaldos, que es donde
menos se mira. El daño estuvo acotado a la máquina: el log de `musubi-backup` del 03-09 y del
04-09 dice `BACKUP_REMOTE vacío y BACKUP_ALLOW_LOCAL_ONLY=1`, así que ningún snapshot salió del
server. gio corrió el tapado sobre los cuatro el 04-09.

**Se verificó con CUATRO mediciones independientes**, porque la primera no alcanzaba: (1) la
consulta lógica —0 filas de pantalla sin tapar—; (2) el barrido de las 39 tablas buscando el valor
del secreto; (3) un barrido de BYTES CRUDOS, porque un `UPDATE` de SQLite manda la página vieja a
la lista de libres y no la borra, así que una consulta lógica limpia puede convivir con el secreto
entero en el archivo; y (4) la cola `","30m0s"]` del `argv` viejo, sobre los 53 archivos legibles.
Las cuatro dan cero.

**La tercera y la cuarta no valían nada hasta tener control positivo.** Un detector que no se probó
contra un caso sucio sólo demuestra que no encuentra nada. Se armó una base de control local con la
misma forma —relleno, la fila objetivo, el mismo tapado— y se midió que el secreto ESTÁ en los bytes
antes del `UPDATE` y NO está después: SQLite sobrescribió el registro en el lugar porque el valor
tapado es más corto. Recién con esa firma validada el cero del server significa algo.

**Pista falsa que conviene dejar escrita**: el barrido marcó en rojo `device_commands.stdout`. Era
`argv[3] = "30m0s"` —el TTL—, no la contraseña. Cinco caracteres alcanzan para un falso positivo, y
la respuesta fue mirar el hash del elemento en vez de creerle a la coincidencia.

De mirar los respaldos salió **A87**: los `pre-redespliegue-*.db` no matchean el patrón de la purga
y no caducan nunca. Es lo que dejó a este cabo con dos archivos que la retención jamás habría
barrido.


- **A85 CERRADO** (2026-09-04) — `pide` sobre una shell no preguntaba nada: `AvisaAlUsuario()` es true para `pide` también, así que el switch, que sólo tenía las ramas de `avisa`, mandaba una notificación y abría el prompt en el acto. La persona recibía un aviso que NO PODÍA CONTESTAR mientras el operador ya estaba adentro. Ahora hace el flujo de dos llamadas de pantalla (migración 45, `ResponderConsentimientoDeShell`, y la respuesta ruteada a las dos tablas con el MISMO `musubi:preguntar`). **La lección es por qué no se veía**: la guarda que recorría los tres caminos fijaba `avisa` en las tres filas — generalizaba sobre los CAMINOS y no sobre los GRADOS, y el agujero estaba en el otro eje. La guarda nueva es una matriz caminos × grados, y apenas se escribió encontró otra: pantalla en `pide` mandaba el aviso Y la pregunta. Lo de `exec` queda abierto en A86.

**2026-09-04 · A76 CERRADO — los contenedores de una Windows eran invisibles, y eran cuatro plataformas
y no tres.**

El agente enumera contenedores desde A42 y lo hacía **sólo en Linux**, porque el bloque vivía
ADENTRO del enumerador de Linux. Sumar una plataforma exigía acordarse de copiarlo, y nadie se
acordó. Es la misma forma que A83 y que el `Detalle` de Windows: N caminos deberían hacer lo mismo,
N-1 lo hacen, y el que falta no rompe nada visible.

**EL COSTO YA ESTABA PAGADO**: medido el 2026-09-02, `musubi-server` reportaba 57 servicios de los
cuales 14 eran contenedores; `davantis-1` reportaba 64 y **ninguno**, con once de Docker Desktop
corriendo. Dos estaban rotos —`supabase_vector` en bucle de reinicio hacía días, `edge-runtime`
muerto hacía tres con código 255— y se encontraron **a mano**, buscando espacio en disco. No falló
ninguna alerta: la serie no existía, así que no había nada que pudiera ponerse rojo.

**EL ARREGLO NO ES COPIAR EL BLOQUE**, que es lo que produjo el cabo: sale a
`enumerarContenedores`, en el archivo sin build tag, y las plataformas la llaman. Escribir la
tercera copia habría dejado la trampa armada para la cuarta.

**Y ERAN CUATRO.** El cabo nombraba Windows; la guarda, al exigirle la llamada a TODOS los archivos
que definen `enumerarServiciosDelSistema`, marcó también a `servicios_otros.go` —el de «el resto de
los sistemas»—. La primera versión de la prueba lo eximía, y estaba mal: `docker` y `podman` no son
de un sistema operativo, y `contenedoresDe` ya trata «la herramienta no está» como `hay == false` en
vez de como un error. Eximirlo dejaba la misma trampa un escalón más abajo, y encima obligaba a
reconocer el stub por su texto, que es un heurístico que envejece. **La regla quedó sin
excepciones.**

macOS se cablea por SIMETRÍA y no por evidencia —no hay ningún Mac en la flota (A3)— y eso queda
escrito donde se cablea: es lo que evita que sea la próxima que se quede afuera cuando aparezca uno.

**LA SEGUNDA MITAD DEL CABO ERA AL REVÉS DE LO QUE SUPONÍA.** Decía que la declaración
`ausente_en: os=windows` de `ServicioReiniciandose` «va a necesitar afinarse a servicios del SCM»
porque un contenedor sí expone reinicios. El selector **no** hay que afinarlo: `verificar-cobertura.sh`
sólo consulta la excusa cuando la serie está AUSENTE, así que en una Windows que reporta
contenedores la serie existe, la máquina cuenta como cubierta y la excusa ni se mira. Lo que había
que corregir es la PROSA, que presentaba al SCM como la historia completa. Ahora dice que ver esa
excusa disparar sobre una Windows significa que esa máquina no corre ningún contenedor — **y eso es
un dato, no una laguna**.

**LA GUARDA MIRA EL TEXTO Y SE DICE POR QUÉ**: los enumeradores viven detrás de build tags, así que
desde Linux ni `go vet` ni una prueba de comportamiento ven a los otros tres. Es el mismo recurso
pobre que el instalador de Windows y el colector del relay, y es el único disponible. Falla cerrada:
la lista se descubre por glob, así que una plataforma nueva entra vigilada por default en vez de
nacer sin guarda. Cuatro sabotajes en rojo, uno por plataforma.

**2026-09-04 · EL FILTRO `device` DE LAS TRES BITÁCORAS COMPARABA UN NOMBRE CONTRA UN UUID.**

`musubi_fleet_log {device:"gio"}` devolvía `total: 0`. Sin el filtro, la MISMA consulta traía los
hechos de gio. Las tres tools de bitácora —`musubi_fleet_log`, `musubi_fleet_shell_log` y
`musubi_fleet_sessions`— pasaban `args.Device`, el NOMBRE que tipeó la persona, a un parámetro que
la capa de memoria llama `deviceID` y que termina en `AND device_id = ?`. Nunca matchea.

**ES EL PEOR MODO DE FALLA QUE PUEDE TENER UNA BITÁCORA: no falla, MIENTE en el sentido
tranquilizador.** «Acá no pasó nada» sobre una máquina que sí tiene historia es peor que un error,
porque un error manda a mirar y esto manda a dejar de mirar. Y es la superficie donde esa mentira
cuesta más: la que se consulta cuando hay que reconstruir qué se hizo en una máquina.

**LOS DOS PARÁMETROS SON `string`, así que cruzarlos no da error de compilación.** Es la forma de
A78 —«el inventario vacío»— otra vez: una capa dice NOMBRE, la de abajo dice ID, y nada las ata. Y
la asimetría es la de siempre: OCHO tools resuelven el nombre antes de usarlo (exec, screen, shell,
servicios, mantenimiento, cronología, contexto, renombrar) y estas tres se quedaron afuera.

**EL ARREGLO NO LLAMA A `DevicePorNombre`**, aunque ése sea el patrón del resto: las tres tools YA
calculan el conjunto de máquinas que esta credencial puede ver, así que el nombre se resuelve contra
ese mapa. Sale sin consulta extra y da gratis la respuesta uniforme —un nombre que no está ahí es
indistinguible entre «no existe» y «no podés»— que es el oráculo que el track evita en todas las
demás. La de sesiones se resuelve POR PROYECTO y no con un mapa único, porque compuerta por
MODALIDAD: la visibilidad depende de cada fila y no de la máquina.

Y un nombre que no existe pasa a ser un **ERROR** y no una lista vacía, porque una lista vacía
afirma «esa máquina no tuvo nada» sobre algo que ni se miró — que es el defecto mismo con otra cara.

**LA PRUEBA NECESITA DOS MÁQUINAS CON HECHOS EN LAS DOS, y eso es todo su diseño.** Con UNA sola
máquina y UN comando, filtrar por su nombre y no filtrar devuelven lo mismo, así que la prueba pasa
IGUAL con el filtro roto — que es exactamente por qué esto sobrevivió. **Demostrado en vez de
afirmado:** con el bug puesto, la prueba nueva se pone ROJA y las dos pruebas viejas de la bitácora
siguen VERDES; y sacando la segunda máquina del test y volviendo a poner el bug, PASA.

REGLA: una prueba de FILTRO necesita al menos dos sujetos y hechos en los dos. Un filtro que se
ignora y un filtro que funciona son indistinguibles sobre un solo sujeto.

**2026-09-04 · A82 CERRADO — la herramienta de despliegue le reemplazaba el inodo a tres archivos que
un contenedor tenía montados, y el peor no estaba en el cabo.**

Un bind-mount de ARCHIVO se pega al inodo, no al nombre. `install`, `sed -i` y `mv` no escriben el
archivo: lo desenlazan y crean otro, así que el contenedor sigue leyendo el anterior —que ya no
tiene nombre— y en un host con SELinux ni lo puede leer, con una recarga que contesta 500 sobre un
archivo de dueño y modo perfectos.

**LO PRIMERO FUE MEDIRLO, con testigo de hard link**, porque comparar el número de inodo no sirve
(un archivo nuevo puede reusar el número que acaba de quedar libre). Con coreutils 9.4 y sed 4.9:
**reemplazan** `install`, `sed -i`, `mv`; **escriben dentro** `cat >`, `tee`, `cp`.

Y eso **refutó la doctrina escrita del propio repo**, que es lo que hacía que el defecto sobreviviera
a su propia documentación. `deploy/README.md` decía «`install` y `cp` crean un archivo nuevo; `cat >`
y `sed -i`… no» y a renglón seguido «`sed -i` lo reemplaza igual que `install`»: `sed -i` no podía
estar en las dos listas, `cp` estaba en la equivocada, y **`mv` no se nombraba** — justo el que
`preparar.sh` usaba sobre el token. Y `deploy/RUNBOOK.md` mandaba «copialo con `cat >` o `install`,
nunca con `sed -i`», permitiendo lo que prohíbe por la misma razón. Las dos frases corregidas, con
la tabla medida y la distinción que decide si un `install` es un defecto: **si el mount es de
ARCHIVO o de DIRECTORIO** (en uno de directorio, un inodo nuevo adentro SÍ lo ve el contenedor).

**SÓLO 3 DE LOS 8 SITIOS QUE EL CABO LISTABA SON DEFECTO**, y eso es la mitad del arreglo: los otros
cinco escriben en `rules/` —mount de DIRECTORIO— o en archivos que nadie monta. Cambiarlos habría
sido ruido en cinco lugares.

**PERO EL PEOR NO ESTABA EN LA LISTA DEL CABO**: `preparar.sh` reescribía `musubi.token` —mount de
archivo— con `mv`, en CADA corrida, y lo hacía guardado por una condición que resultó ser una
**tautología**. Medido: verdadera con salto final, sin salto, y con el archivo vacío. No se puede
preguntar por un salto final con `$( )`, porque la sustitución se los come, así que las dos mitades
del `||` daban verdadero por caminos distintos y el `if` no protegía nada. O sea que cada
`preparar.sh` dejaba a Prometheus leyendo un token sin nombre, con un 401 y un archivo de permisos
perfectos — y en la corrida donde el token se acababa de crear, el comentario de arriba promete no
tocarlo.

**EL ARREGLO SON DOS CAMINOS Y NO UN REEMPLAZO**, porque `cat >` exige que el destino exista: una
función `poner` que usa `install` cuando el archivo NO está (primera instalación en una máquina
limpia) y escribe dentro del inodo cuando sí (redespliegue). Verificado con testigo en los tres
caminos: crea con el modo correcto, `nlink=2` en el redespliegue —incluido el token en `0400`, que
necesita un `chmod u+w`—, y con el origen ausente **no vacía** el destino, porque `> destino` lo
trunca en el acto y dejar una configuración vacía es peor que la vieja.

**Y FALTABA LA MITAD QUE ENTREGA**: conservar el inodo no alcanza. Alertmanager relee su
configuración sólo cuando se lo piden, y el guion recargaba únicamente a Prometheus — así que el
`chat_id` quedaba en el archivo y no en memoria, con el guion terminando en verde. Agregada su
recarga, que no aborta si no contesta (este guion también corre antes de que los contenedores
existan) y dice qué hacer.

**TRES GUARDAS, Y UNA QUE NO SE ESCRIBIÓ A PROPÓSITO.** Una revisión adversaria probó que un
clasificador estático genérico —«marcá toda escritura a un destino montado»— es DECORATIVO: queda
ciego exactamente en los sitios peores, porque las escrituras peligrosas pasan por variables
intermedias (`$TOKEN_FILE`, `$SECRETOS`) y no por el nombre del archivo, y además da falsos
positivos que dejarían el repo arreglado en rojo. Así que el reparto es otro: **la persona declara
qué mount es de archivo y qué mount es de directorio** —lo único que un regex no puede saber— y la
prueba obliga a que esa declaración exista y hace cumplir su consecuencia. Resuelve las asignaciones
`VAR="$DEST/algo"` y **falla cerrada** si aparece una indirección que no sabe resolver, porque
dejarla pasar es exactamente cómo esta guarda se apagaría sola. Un mount nuevo sin clasificar la
pone roja.

Cinco sabotajes en rojo, incluido el `mv` sobre el token **por variable** —donde el clasificador
genérico era ciego— y el fallo cerrado ante una indirección nueva.

**2026-09-04 · A80 CERRADO — la comparación que nadie había hecho encontró algo mejor que un campo que
falta: un campo que miente.**

El cabo pedía dos cosas. La primera —`uptime_seg` en cero— **ya estaba contestada y el registro no
se había enterado**: `deploy/RUNBOOK.md` declara que ese endpoint no publica
`node_boot_time_seconds` y que no se completa con el reloj del cerebro, «los relojes difieren y el
número saldría con esa deriva encima». Es la rama legítima de las dos que el cabo ofrecía
—«declarando que ese camino no puede y por qué»— escrita en otro documento. El cabo seguía
preguntando algo que el RUNBOOK ya respondía.

La segunda era la que valía: «conviene revisar de paso si le faltan otros campos, nadie comparó
nunca lo que ese guion manda contra lo que manda el agente». La comparación encontró un defecto
peor que un campo ausente. En `MuestraDesdeExposicion`, el swap asignaba su TOTAL **afuera** del
`if` que exige el libre:

    if total, hay := l.Num(ExpSwapTotal); hay {
        m.SwapTotal = uint64(total)          // ← afuera del par
        if libre, hay := ...; hay { m.SwapUsada = ... }
    }

La memoria y el disco lo asignan ADENTRO, y el bloque del disco tiene la regla escrita **tres líneas
más abajo**: «un disco total con el usado en cero se dibuja como un disco vacío». El swap era el
único de los tres que la rompía. Un endpoint que publica `SwapTotal` y no publica `SwapFree` dejaba
el total puesto y el usado en cero, y como el exportador compuerta las dos series con
`SwapTotal > 0`, emitía **`swap_used_bytes 0`** — que no es «no medido»: AFIRMA «esta máquina tiene
swap y no usa nada», sobre una máquina de la que nadie midió eso. Y engaña más que la mayoría,
porque un swap en cero se lee como una máquina holgada.

La guarda prueba **los tres pares juntos** y no sólo el que fallaba: si la regla vale para la memoria
y para el disco, una prueba que mire sólo el swap deja la forma del defecto intacta para el cuarto
par que alguien agregue. Con control positivo por fila —con el par completo los dos campos se
llenan— porque sin eso un parser que dejara de reconocer la métrica daría cero en los dos casos y la
aserción pasaría por la razón equivocada. Dos sabotajes en rojo, y el del swap es el defecto tal
cual estaba.

**2026-09-04 · A83 CERRADO — `avisa` sobre una shell no le avisaba a nadie, y la causa era un bloque copiado.**

A83. `exec` y `pantalla` encolaban su aviso al usuario de la máquina desde A57. La shell tenía
**sólo la rama del agente que NO sabe notificar** —la que deja una línea en el log— y ninguna para
la máquina que sí sabe: el `if` no tenía `else`. Así que justo donde el aviso podía entregarse,
abrir una terminal no le decía una palabra a quien estaba sentado ahí.

Que fuera la shell es lo peor. `methods_shell.go` dice de los tres ejes que éste «es el que MÁS le
corresponde a la shell», y su propio archivo de pruebas argumenta que una shell interactiva se lleva
puestos los otros dos permisos: «quien obtiene un prompt corre lo que quiera, las veces que quiera,
sin que nadie vuelva a mirar un argv». El eje estaba escrito, la razón estaba escrita, y la mitad
que avisa no estaba.

**ARREGLAR SÓLO LA SHELL DEJABA LA CAUSA INTACTA.** El bloque que encola estaba COPIADO en pantalla
y en exec, así que sumar un camino exigía acordarse de copiarlo por tercera vez — y la shell fue el
que nadie copió. La primera versión de este arreglo escribió esa tercera copia; la otra sesión lo
señaló y tenía razón: habría dejado la misma trampa armada para el cuarto camino. Quedó **un solo
`encolarAvisoDeAcceso`** con las tres frases juntas en constantes —leerlas una debajo de la otra es
lo que deja ver si dos se parecen demasiado— y lo único que se queda en `exec` es su
**estrangulador**, que sí es propio suyo: un exec puede venir en ráfaga, una shell se abre a mano.

**APARECIERON DOS MÁS EN EL MISMO SITIO**, los dos en el único lugar donde alguien mira cuando
`avisa` no avisa:

- `avisarUnaVezPorDevice` estrangulaba por `deviceID` **solo**. Con tres llamadores, la primera
  pantalla se comía el presupuesto y los `exec` y las shells de esa máquina **no dejaban nunca una
  línea**. La clave lleva ahora la operación.
- Y su texto decía «se abrió una pantalla» **en los tres caminos**: dos de cada tres líneas del log
  nombraban una operación que no había pasado. Misma clase que un doc pegado a la declaración
  equivocada, en el peor lugar posible.

**LA GUARDA RECORRE LOS TRES Y NO SÓLO LA SHELL**, porque el defecto era de la forma:
`TestTodoCaminoQueHonraAvisaLeAvisaAlUsuario` exige que cada camino encole, que el texto NOMBRE a
quien entra y que diga QUÉ está pasando, distinto en cada uno. Con control negativo: una máquina que
no declara saber notificar **no** recibe un aviso que nadie va a mostrar, porque prometer una
notificación que no se puede entregar es lo que este eje viene a evitar.

Ninguna prueba lo atrapaba porque **ninguna combinaba las dos condiciones**: `avisa` con una máquina
que declara saber notificar. Las de shell probaban `prohibido`, que bloquea antes; las de aviso
probaban pantalla y exec.

Dos trampas que la prueba encontró y que la habrían hecho pasar por el motivo equivocado: **pantalla
exige que la máquina esté LATIENDO** (sin latido sale antes con «no hay a quién entregarle la
contraseña de sesión», y se estaría midiendo un rechazo en vez del aviso), y **`exec` sin `no_wait`
espera 45 s** el resultado de un comando que ningún agente va a reportar.

Cuatro sabotajes en rojo, uno por camino más el control negativo. Commit `9b56faa`.

**2026-09-02 (sáb) · UNA MÁQUINA CAÍDA DEJA DE PRODUCIR TRES ALERTAS.**

Prometheus no borra la serie de una máquina muerta: **la CONGELA**. Conserva el último valor hasta
que caduca, así que una comparación sobre ese valor se sostiene indefinidamente — y el `for:`, que
existe para filtrar picos, **la confirma en vez de descartarla**.

Medido con `davantis-1` caída: el tablero mostraba `MaquinaCaida` (verdadera) **más `CPUSostenida` y
`MaquinaLateSinMedir`** disparando sobre la última muestra que llegó antes de morir. Dos de las tres
describían una máquina que no estaba, y `MaquinaLateSinMedir` afirmaba textualmente «late pero dejó
de medir» de algo que no late.

**El patrón que lo arregla YA EXISTÍA** —`ServicioCaido` usa `unless on(device) (musubi_fleet_device_up
== 0)` desde S12— y estaba aplicado en **3 de 15** reglas. Ahora está en las 12 que leen una serie
que se congela. `unless` y no `and up == 1` por una razón concreta: conserva las etiquetas del lado
izquierdo, y con `and` el mensaje perdería su `{{ $labels.service }}`.

**EL CASO INCÓMODO, aceptado a sabiendas**: si una máquina se cae PORQUE se le llenó el disco,
`DiscoPorLlenarse` deja de sonar y sólo queda `MaquinaCaida`. Sobre una máquina que no está no se
puede accionar nada, el dato sigue en Prometheus, y un aviso que no se puede atender sólo entrena a
ignorar el canal.

**LA PRUEBA FALLA CERRADA**, que es lo que la hace durar: la lista es de EXCEPCIONES, no de reglas a
vigilar. Una métrica de flota nueva entra vigilada por default y hay que declararla si no
corresponde; al revés, nacería sin guarda y en silencio.

**Y UN SABOTAJE ENCONTRÓ UN AGUJERO EN MI PROPIA PRUEBA.** La comprobación de las excepciones estaba
DESPUÉS del filtro «¿lee una serie que se congela?», y `MaquinaCaida` lee `musubi_fleet_device_up`,
que está en la lista de las que no se congelan — así que esa rama era **inalcanzable justo para las
dos que más importan**. Se le podía poner la guarda a `MaquinaCaida`, dejándola imposible de
disparar —la flota entera sin aviso de máquina caída— y el test pasaba en verde. Tres sabotajes: dos
fallaron como debían y el tercero encontró esto.

Resultado en producción, con la máquina todavía caída: **de tres alertas por un evento a una.**


**2026-09-02 (vie) · A69 CERRADO — gio vuelve al servidor público, y la flota queda partida en dos.**

El cabo decía que migrar al relay propio dejó afuera a todo cliente que no esté en la malla: una PC
de logística sin tailnet dejó de ver a `gio`. Se anotaron tres salidas y **gio eligió la (c)**:
devolver esa máquina al servidor público.

**Hecho y verificado contra el servidor, no contra el archivo**, que es la distinción que este track
paga cada vez que la saltea:

	rendezvous_server = 'rs-ny.rustdesk.com:21116'   ← lo escribió RustDesk al registrarse
	--get-id: 132570932                              ← el MISMO id de antes
	rs-ny.rustdesk.com:21116 -> True

**EL ID NO CAMBIÓ, Y ESO NO FUE SUERTE.** El `RustDesk.toml` ya traía `rs-ny = true` en
`keys_confirmed`: la máquina había estado en el público antes de la migración y su registro seguía
vivo ahí. Por eso la vuelta fue limpia y **no hubo que tocar `rustdesk_id` en el cerebro** — con un
id nuevo habría que haberlo actualizado a mano, y la detección de colisiones (A13) habría visto un
cambio que no era un ataque.

**LA LECCIÓN DE A35 SE APLICÓ, Y ESTA VEZ EN EL ORDEN CORRECTO.** Editar el `.toml` de una app viva
no sirve: el proceso que sobrevive lo reescribe desde memoria. El script **aborta y vuelve a
levantar RustDesk** si al momento de escribir queda un proceso; midió `procesos vivos: 0` antes de
tocar nada. Y son **DOS configuraciones**, la de `meirn` y la del servicio en
`C:\Windows\ServiceProfiles\LocalService`: la del servicio es la que manda, y es la que la
interfaz nunca hubiera arreglado sola. Las dos quedaron sin rastro del relay propio, con las cuatro
copias de respaldo al lado.

**Se sacaron cuatro líneas y ninguna más**: `rendezvous_server`, `custom-rendezvous-server`,
`relay-server` y `key`. El `RustDesk.toml` —id cifrado, contraseña, par de claves— **no se tocó**.

**LA CONSECUENCIA, QUE NO ES UN CABO PERO HAY QUE DECIRLA.** La flota queda con las dos Windows en
servidores de ID DISTINTOS: `gio` en el público y `davantis-1` en el relay propio. **No se ven entre
ellas** — es exactamente la situación que en A35 dejó a `davantis-1` sin poder llegar a `gio` para
arreglarla. Hoy no molesta porque `davantis-1` está caída, pero va a molestar cuando vuelva.

Y queda una pregunta abierta para el operador, que no se decide desde acá: **el relay propio ahora
sirve a UNA sola máquina**. Si `davantis-1` también volviera al público, el relay no tendría a
nadie; si se queda, hay que sostener un relay para un solo cliente.


**2026-09-02 (qui) · EL MAPA DE COBERTURA — «¿esa regla vigila a ESTA máquina?»**

No cierra un cabo numerado: cierra una PREGUNTA que no se podía contestar desde ningún lado, y que
resultó ser la de un nivel más adentro que la de A73.

`verificar-despliegue.sh` contesta «¿está la regla cargada?». Con las 35 reglas desplegadas y
**todas sus métricas presentes** —verificado, no supuesto—, se midió esto:

	TemperaturaAlta        1 serie de 4 máquinas
	CargaPorCoreAlta       2 de 4
	ServicioReiniciandose  54 series, TODAS del servidor  → 0 de las 2 Windows
	ServicioLento          1 serie                        → 1 servicio de 184

Cada hueco tenía una razón buena —Windows no tiene load average, el SCM no expone reinicios, A2
sigue abierto— y **ninguna se podía leer**. La regla cargada, su métrica presente, y esa dimensión
de esa máquina a ciegas. Verde por el motivo equivocado, sin que hubiera un bug en ningún lado.

`deploy/verificar-cobertura.sh` cruza, por máquina y por regla, si existen las series que esa
expresión necesita. Hoy: `musubi-server` 18/19, las dos Windows 13/16, `altura-db` 9/10.

**LA RAZÓN LA ESCRIBE LA REGLA**, en su anotación `ausente_en:`, no el verificador. Misma forma que
el `# despliegue:` de A73 y por lo mismo: un catálogo de excepciones que vive en el verificador se
desincroniza de las reglas y termina perdonando huecos que ya no corresponden.

**TRES CASILLEROS, y ésa es la decisión de diseño que hace útil el informe.** Un límite estructural
(`os=windows`: no hay load average que activar, no lo va a haber nunca) NO es lo mismo que una
cobertura opt-in sin activar (`sin-declarar`: la serie aparece en cuanto alguien la configura).
Meter la segunda en la primera habría borrado del informe que `ServicioLento` cubre 1 servicio de
184 — que no es una falla, pero tampoco es cobertura.

**DOS BUGS DE MODELADO PROPIOS, y salieron de leer las expresiones en vez de contar métricas.**
`A unless B` exigía `B` como cobertura, lo que invierte el sentido de `MaquinaSinInventario` —que
existe justamente para avisar que esa serie FALTA—. Y una regla que ya se auto-limita con
`{tier="A"}` no necesita que nadie le declare el hueco: pedir la declaración sería escribir dos
veces la misma decisión, y dos copias se contradicen el día que alguien cambia una.

**Y UN FALSO VERDE PROPIO, que es lo que más vale de la entrada.** Al juntar las 25 consultas en una
sola conexión (100 s → 2,7 s) las que llevaban espacios se partieron en varios argumentos. No volvió
una sola serie, y el informe dijo `0/0 · toda ausencia de cobertura está declarada` — **la frase más
tranquilizadora posible sobre nada**. Es exactamente la enfermedad que este verificador vino a cazar,
cometida por el verificador. Ahora corta con error sobre el conjunto vacío y una prueba lo custodia.

Cinco sabotajes ejecutados, uno end-to-end contra producción. **Y quedó anotado lo que NO mira**: el
contenido de cada regla (un umbral que cambió tiene el mismo nombre), y las máquinas que no están
enroladas — que es justamente **A77**.


**2026-09-02 (qui) · A72 CERRADO — 31 GB, y el hallazgo es que casi nada era basura.**

`davantis-1` estaba al **6,8 %** de disco (15,8 GB de 232,1) con `DiscoPorLlenarse` disparando. Hoy
está al **20,1 %** (46,8 GB). Pero lo que enseñó el cabo no es el número: es lo que costó llegar a
él.

**LA HIPÓTESIS INICIAL ERA QUE SOBRABA BASURA, Y ERA FALSA.** Se pidió «limpiá todo lo que no se
use», y al verificarlo **casi todo estaba instalado y en uso**:

  · `Riot Games`, 42,25 GB —el ítem más grande del disco— tenía escritura de ayer. No era el
    anti-cheat tocando archivos al arrancar: el `LeagueClient.log` mostraba una sesión de las 17:03
    a las 23:49. Se jugó. Descartado como candidato **por evidencia, no por prudencia**.
  · `Docker`, 30,37 GB, tenía once contenedores arriba hacía 21 horas: el Supabase local de
    `altura-erp`. Infraestructura viva, no un resto olvidado.

Lo que de verdad no se usaba sumaba **1,89 GB** (`hermes`, 56 días sin tocarse). Nada más. El resto
del espacio salió de **cachés que se regeneran** —`Temp` 9,02, `go-build` 7,16, modcache de Go 4,39,
`.cargo/registry` 1,29, `npm-cache` 1,19, shaders de AMD 0,99— y de **datos que gio decidió soltar**
(`curseforge` 3,44 y `.lunarclient` 1,31, sin uso hacía un mes).

**EL MÉTODO FUE EL DATO, NO LA HEURÍSTICA.** Cada carpeta se juzgó con tres hechos: si el programa
figura instalado, si su proceso corre ahora, y cuál es el archivo más nuevo que tiene adentro. Sin
eso, `Riot Games` era el candidato obvio por tamaño — y borrarlo habría sido borrar algo que se usa
todos los días.

**LO QUE SE DECIDIÓ NO HACER, Y POR QUÉ.** Quedan 7,99 GB reclamados **adentro** del disco virtual de
Docker (38 imágenes → 28, cero huérfanas) que NO aparecen en `C:`: un `.vhdx` no se encoge solo.
Devolverlos exige apagar Docker y correr `diskpart` sobre el archivo donde vive la base del Supabase.
Cuando se planteó, el umbral ya se había cruzado sin eso — **la razón para aceptar el riesgo se había
evaporado mientras se trabajaba**, y se volvió a preguntar en vez de ejecutar la respuesta vieja.
Gio eligió no compactar. El purgado igual sirve: el disco virtual deja de crecer.

**Y UN GOTCHA DEL CANAL DE EXEC, que ya está en la memoria.** La primera tanda intentó borrar seis
cachés (310.000 archivos) en un solo comando, se pasó del `timeout_seg: 540` y **el agente la mató a
mitad**. La salida sólo llega cuando el comando TERMINA, así que un corte deja sin saber qué se
borró. Con caché da igual —npm, Go y Cargo se re-descargan— pero el mismo patrón sobre datos deja una
instalación a medias en silencio. Desde entonces: **un comando por objetivo**. Medido de paso:
`Remove-Item -Recurse` hace unos 300 archivos por segundo; `go clean -modcache` liberó 4,39 GB en
298 s haciendo el trabajo por fuera del pipeline de PowerShell.

**Sin efecto colateral**: los once contenedores siguieron arriba durante todo el purgado, y
`DiscoPorLlenarse` se apagó sola — no se tocó su umbral.


**2026-09-02 (qua) · A68 Y A73 CERRADOS — y los dos son la misma enfermedad vista de dos alturas.**

**A68 · un agente que se quedó atrás era invisible.** `agent_version` se guardaba y
`musubi_fleet_list` la mostraba, pero nada AVISABA: un agente veinticuatro versiones atrás se veía
idéntico a uno al día. Se descubrió de casualidad el 2026-09-01, mirando otra cosa, y el costo fue
concreto — A67 se había desplegado el día anterior y **no podía correr en las dos máquinas para las
que se escribió**, porque su binario no tenía la capacidad.

Ahora lo dice `musubi_fleet_device_agent_stale`, y **la decisión que hace útil a la métrica es qué
compara**. El cerebro corre `0.130.0-flota.38a0a9f` y los Windows `0.130.0-flota.e140e0c`: mismo
release, commits distintos, que es lo normal —el binario de Windows se cruza a mano y el del
cerebro se redespliega varias veces por día—. Comparando la cadena entera, **la flota entera queda
marcada después de cada despliegue**, y se queda así hasta que alguien cruce el binario a cada
máquina. Una alarma encendida siempre es una alarma apagada. Por eso compara el NÚCLEO semver.

**Y eso deja un hueco que está declarado, no descubierto después**: una capacidad que entra al
cerebro sin tocar el archivo `VERSION` no se ve. La comparación mide lo que VERSION declara, y
VERSION lo bumpea una persona.

**Los tres «no sé» son distintos y se separan a propósito.** Un Tier B no corre nuestro binario:
ausente. El CEREBRO sin su versión (un build sin ldflags): ausente también, porque marcar a la
flota entera sería culparla de un problema nuestro y mandar a alguien a revisar diez agentes sanos.
Una versión ilegible: ésa SÍ se responde, con 1 — no sabemos cuánto se atrasó, sabemos que no es la
nuestra.

La versión **no viaja como etiqueta**, y eso ya estaba escrito en `labelsDeFlota` desde antes: una
etiqueta con la versión deja la serie re-etiquetándose sola en cada actualización, con las viejas
huérfanas. Ahora además hay una prueba que lo custodia.

**A73 · las guardas validaban el repo y producción divergía.** `TestLaCadenaDeAlertasSeVigilaASiMisma`
pasaba en verde mientras el job `alertmanager` no estaba desplegado: sin ese scrape,
`CadenaDeAlertasFallando` —la alerta que vigila que las alertas se entreguen— no podía dispararse
nunca. La guarda leía `deploy/prometheus/prometheus.yml`; el servidor corría otro archivo.

Se cierra por **dos caminos, porque las dos mitades del problema son distintas**.

**A pedido**: `deploy/verificar-despliegue.sh` le pregunta a las APIs —no a los archivos—, que es la
única respuesta que importa: un archivo correcto que Prometheus no releyó se ve igual que uno bueno.
Es el error que costó una hora el 2026-08-31, cuando un `sed -i` sobre un bind-mount cambió el inodo
y la recarga contestó 200 sobre el archivo equivocado. Distingue tres cosas que se ven parecidas y
se arreglan distinto —sin desplegar, desplegado a medias, y reglas huérfanas de un despliegue
anterior— y **no denuncia los archivos parkeados a propósito**, que lo declaran en su propia línea
`# despliegue:`. Un informe que denuncia lo que está bien deja de leerse a las dos semanas.

**Desatendido**: cada archivo de reglas vigila el conteo del OTRO. **Cruzado, y ése es el punto**: un
archivo que declara su propio conteo se despliega junto con el conteo, las dos mitades se mueven a la
vez y la comprobación no falla nunca. Cruzándolos, un despliegue a medias rompe la simetría en la
dirección que sea y alguno de los dos grita. Se probó en producción de la única forma que vale: las
dos alertas estuvieron disparando mientras el repo tenía 4 reglas que el servidor no, y se apagaron
solas al desplegarlas.

Y `ScrapeQueElRepoDeclaraYNoExiste` cubre el caso exacto que abrió el cabo, con la distinción que
importa: `up == 0` es «no contesta»; acá el job **ni existe**, así que ninguna regla que use sus
métricas puede dispararse. Una prueba compara esa lista contra los `job_name` del repo, en las dos
direcciones — un scrape nuevo sin vigilar rompe la suite, y vigilar uno que no existe también.

**EL NÚMERO DE LA CUSTODIA NO PUEDE PUDRIRSE**, que era el riesgo obvio de esta forma. Lo calcula la
suite desde el YAML: agregar una alerta sin actualizar el conteo del archivo que la custodia rompe
las pruebas **en el repo**, antes de que la alarma quede encendida en producción para siempre.

**LO QUE NINGUNO DE LOS DOS MIRA, dicho acá y en el encabezado del script.** El contenido de cada
regla: un umbral que cambió en el repo y no en producción tiene el mismo nombre y no se ve. Los
scrapes de sitio, que son por sitio a propósito. Y las máquinas de la flota, que las cubre A68.

**Ocho sabotajes ejecutados, y el primero enseñó lo de siempre**: no compilaba (`declared and not
used`), así que la prueba ni corrió y el silencio se veía igual que una guarda que funciona. Se
reescribió para que compilara, y ahí sí falló — con el síntoma exacto que se buscaba: la máquina al
día marcada como atrasada.

**Y EN EL CAMINO CAYÓ EL MISMO BICHO EN LA MÁQUINA QUE NO ESTÁ EN LA FLOTA.** El `musubi` local de
`Davantis` era `0.107.0` del 27 de agosto —veintitrés versiones atrás— y su daemon MCP no arrancaba:
`el esquema de la base es más nuevo que este binario`. El fail-closed de las migraciones hizo
exactamente su trabajo y dijo qué hacer. Es A68 otra vez, y **`agent_stale` no lo habría visto**:
esa máquina no está enrolada. Queda dicho porque el patrón es el mismo y el remedio no alcanza.


**2026-09-02 (ter) · A71 CERRADO — el script que actualiza el agente vivía sólo en las máquinas.**

`cambiar-agente.cmd` reemplaza el binario del agente, con prueba de latido y vuelta atrás. Y hasta
hoy **no estaba en el repo**: existía en las dos Windows, escrito a mano, sin versionar y sin una
sola prueba. Eso es lo que explica que tuviera dos fallas y que ninguna se hubiera visto — no eran
sutiles, no había dónde mirarlas.

**Una · tomaba su carpeta de `%LOCALAPPDATA%`.** Con el agente corriendo como SYSTEM eso apunta a
`C:\WINDOWS\system32\config\systemprofile\AppData\Local`, no a la instalación. El script no
encontraba el binario nuevo, escribía «NO HAY BINARIO NUEVO» y salía sin tocar nada: **fallaba en
silencio, que es justo lo que ese script existe para no hacer.** Ahora usa `%~dp0`, lo único que no
depende de quién lo ejecuta.

**Dos · no mataba al proceso viejo.** `schtasks /end` termina la tarea, no al hijo que el envoltorio
oculto dejó corriendo. Y como el paso [2] RENOMBRA el binario en uso —el truco que hace posible
todo esto— ese proceso sigue vivo desde `musubi.exe.viejo`. En `davantis-1` un agente **v0.106.0
zombi llevaba horas latiendo** después de una actualización que el log daba por exitosa, y por eso
la máquina figuraba en la versión vieja: el zombi ganaba la carrera del latido. Además tomaba el
archivo, así que el `del` daba «Access is denied» y disparaba el rollback.

**La matanza va por RUTA EXACTA, no por nombre de imagen**, y eso no es prolijidad: en estas
máquinas también corre la app de escritorio en `AppData\Local\Programs\musubi\musubi.exe`. Un
`taskkill /IM musubi.exe` la cerraría de un saque. Se descubrió mirando la lista de procesos antes
de matar — un patrón ancho (`*\Musubi\*`) que se había escrito para el arreglo la habría barrido.

El instalador ahora lo copia de su lado, así que una máquina nueva nace pudiendo actualizarse. Si
falta, lo dice en amarillo y sigue: no poder auto-actualizarse no es motivo para no instalar.

Tres sabotajes ejecutados. Y la prueba **falló primero contra el script correcto**: su aserción de
«no matar por nombre de imagen» matcheaba el COMENTARIO que explica por qué no se hace. Una guarda
que no distingue el código de su explicación prohíbe documentar la decisión.

**2026-09-02 (bis) · A70 CERRADO — `Automatic` no significa lo mismo en Windows que `enabled` en systemd.**

Actualizar los dos agentes Windows encendió **dieciséis `ServicioCaido`** de golpe. Ninguno era
real: `sppsvc`, `MapsBroker`, `edgeupdate`, los updaters de Google y Edge, `asus`. Todos
**automáticos y apagados por diseño** — `sppsvc` corre cuando Windows valida la licencia y se
apaga, `MapsBroker` sólo si alguien abre Mapas, los updaters cuando toca actualizar.

**La primera explicación fue equivocada y conviene decirlo**: se leyó como «servicios manuales que
no deberían reportarse», y el filtro que los descarta ya existía y estaba bien. Al medirlo, los
cinco daban `StartMode=Auto`. El problema no era el filtro: era su premisa.

`enabled` en systemd significa «arranca al boot y tiene que estar corriendo». `Automatic` en
Windows **no significa eso**: un servicio puede declararse automático y ser *delayed* o
*trigger-start*, y quedarse apagado hasta que algo lo despierte. El código estaba bien escrito
para el sistema equivocado.

**Lo que lo separa es un dato, no una heurística.** Medido en `gio`: los 8 automáticos detenidos
tenían `ExitCode=0` y `ServiceSpecificExitCode=0`. Cero es «terminó bien»; 1067 es «se murió»;
1077 es «nunca arrancó desde el boot». `Get-Service` no expone ese campo — `Win32_Service` sí, y
en la misma llamada— así que se cambió de fuente.

**Estado nuevo: `ocioso`**, que es «detenido POR DISEÑO». No emite `musubi_fleet_service_up` ni en
0 ni en 1, que es la misma regla que gobierna el resto del exportador: un valor que no aplica no
se exporta como cero. La serie ausente deja a `ServicioCaido` sin nada que matchear. Cuando ese
mismo servicio se muera de verdad, el agente lo reporta `fallado`, la serie aparece en 0, y la
alerta dispara — lo que desaparece es el ruido, no la señal. Y `ocioso` no cuenta como caído para
las políticas, así que ninguna acción automática se dispara contra un servicio que está bien.

**Tres sabotajes ejecutados, y el segundo enseñó algo.** El primer intento de sabotear la regla
del ExitCode **no aplicó el cambio** —el `python` no matcheó— y no imprimió nada; el segundo
intento **no compiló** (`declared and not used`), así que la prueba tampoco corrió. Recién el
tercero, escrito para compilar, la hizo fallar. *Un sabotaje que no llega a ejecutarse se ve
igual que una guarda que funciona*, y las dos veces lo que se vio fue silencio.

**El número vivía en el código y no acá, y eso se arregla el 2026-09-02.** `A70` se cita en
`internal/fleet/servicio.go`, `internal/mcp/fleet_prometheus_servicios.go`,
`cmd/musubi/servicios_windows.go`, `cmd/musubi/servicios_parsers.go` y dos pruebas —seis archivos—,
y esta entrada contaba el trabajo **sin nombrarlo**: quien seguía la pista desde un comentario del
código llegaba a un registro donde `A70` sólo aparecía de refilón, dentro de la nota de A2. Un
número que el código usa y el registro no define es la misma enfermedad que A33, vista del otro
lado.

**2026-09-02 · A35 CERRADO — las dos máquinas en el relay propio, y el instalador tenía un bicho.**

El relay llevaba desde el 27 de agosto corriendo, sano por las tres vías que existían, y con la
tabla `peer` **en cero**. Hoy tiene dos:

    1740888405  ·  davantis-1  ·  2026-09-01 17:52
     132570932  ·  gio         ·  2026-09-02 02:53

**Cada máquina falló por un motivo distinto y ninguno era el relay.**

`davantis-1` tenía la config bien y no llegaba: el NordVPN le cortaba la ruta al tailnet. Se
resolvió con split tunneling. Y ahí se midió lo que quedó anotado en A31: **la autorización es por
ARCHIVO** — desde esa máquina PowerShell no alcanza ni el puerto del cerebro mientras el agente le
late cada 30 s. Toda administración remota que no sea el propio agente está cortada ahí, y
cualquier medición hecha con otra herramienta mide otra cosa. Costó dos diagnósticos equivocados.

`gio` tenía la red bien y la config se le revertía. La causa: **editar el `.toml` de una app que
está corriendo no sirve** — el proceso que sobrevive lo reescribe con lo que tiene en memoria. La
primera vez se vio «Access is denied» en dos procesos del `taskkill` y se siguió igual; por eso se
perdió. La segunda vez, con el agente ya como SYSTEM, `procesos vivos: 0` antes de escribir, y las
DOS configs —la del usuario y la del SERVICIO— quedaron. La del servicio es la que manda y es la
que la interfaz nunca hubiera arreglado sin el candado.

**EL ORDEN IMPORTABA Y SE VIOLÓ.** Con una migrada y la otra no, las dos quedan en servidores de ID
distintos y **no se ven**, así que desde `davantis-1` ya no se llegaba a `gio` para arreglarla. La
regla «la máquina desde la que operás, al final» estaba escrita desde el principio; se rompió
porque el camino automatizado funcionó justo en la que no correspondía y nadie re-evaluó el orden
cuando eso pasó.

**Y EN EL CAMINO CAYÓ UN BICHO DEL INSTALADOR, que es el hallazgo más limpio de la sesión.**
`-AlArranque` y el endurecimiento del `device.token` eran **mutuamente incompatibles**: el token
queda con una sola regla ACL —el usuario que instaló— y la tarea corre como SYSTEM, que entonces no
puede leer su propio token. La tarea decía «Attempted to run», volvía a `Ready` al instante, y la
máquina quedaba fuera de la flota sin un solo mensaje de error.

Lo que hace que valga la pena contarlo: **el instalador tiene un paso que existe justamente para no
fallar en silencio** —prueba un latido real antes de crear la tarea— y ese paso pasa el token por
VARIABLE DE ENTORNO, corriendo como el usuario. Nunca abre el archivo. Probaba un camino distinto
del que la tarea iba a usar, y daba verde sobre una instalación muerta.

Arreglado, con guarda y dos sabotajes ejecutados. Y de paso quedó dicho que negarle el token a
SYSTEM no era una defensa: SYSTEM puede tomar posesión de cualquier archivo de la máquina.

**Lo que `gio` ganó de yapa:** corre al arranque como SYSTEM, así que ya no depende de que alguien
inicie sesión —el modo de fallo que la dejó tres días fuera de la flota— y `exec` tiene permisos de
administrador. El precio, tomado a sabiendas: sesión 0, `puede_preguntar` en false, y un `pide` que
se endurece a `prohibido` en esa máquina.

**2026-09-01 · A67 CERRADO — la alcanzabilidad se le pregunta al CLIENTE, no al servidor.**

El colector del relay sondeaba sus tres puertos desde el propio `musubi-server`. Eso verifica que
el servicio contesta ahí, que es lo único que ese punto de vista puede ver — y no es la pregunta.
La pregunta de un relay es si un CLIENTE lo alcanza.

Vino diciendo `OK` desde que se instaló mientras la tabla `peer` estaba en cero y ningún cliente
había llegado nunca. Medido el 2026-09-01, con el relay «sano» por las tres vías que existían —dos
contenedores arriba y los tres puertos contestando—: `davantis-1` daba `tcp21116=False` y `gio`
daba `True` contra el MISMO puerto. **La salud era distinta según quién preguntara, y el chequeo
sólo conocía la respuesta del que nunca falla.** La causa concreta fue el VPN de una de las dos
(A31), pero el agujero es independiente de la causa: un punto de vista único no puede medir
alcanzabilidad.

**Cómo se cerró.** El agente sondea, en cada latido, los destinos que le declararon en
`MUSUBI_ALCANCE` (`host:puerto`, hasta cuatro, en paralelo para que cuatro timeouts no se sumen
adentro de un latido de 30 s). El resultado viaja **dentro de la muestra**: es una medición que la
máquina toma de su entorno, con el mismo dueño y la misma frecuencia que la CPU. Y como
`last_sample` es una columna de TEXTO con ese JSON, **no costó migración** — una muestra vieja sin
el campo se lee igual, con la lista vacía.

**AUSENTE NO ES FALSO, y acá decide si la alerta sirve o es ruido.** Una máquina sin destinos no
emite la serie. Si emitiera `0`, toda la flota sin configurar dispararía desde el día uno — que es
exactamente cómo se le enseña a alguien a ignorar el canal entero.

**La métrica dice «llego a TODO» y no lleva etiqueta `destino`.** Sus valores los elige quien
configura cada máquina, así que como etiqueta serían cardinalidad sin techo por flota. Cuál falla
se responde en `musubi_fleet_list` (`no_alcanza`, y sólo los caídos), que es la misma decisión que
este track ya había tomado con el desglose de servicios. Se llama `musubi_fleet_device_reach_up`
—familia `device_`— así que cae bajo el `drop` del scrape que se angostó ayer y no hizo falta
tocar la config de Prometheus.

**Y EN EL CAMINO CAYÓ UNA GUARDA QUE NO GUARDABA.** La alerta nueva citaba
`deploy/RUNBOOK.md#maquinaquenoalcanzasudestino`, una sección que todavía no existía, y
`TestCadaRunbookDeUnaAlertaApuntaAUnaSeccionQueExiste` **pasó en verde**: su patrón exigía que la
anotación EMPEZARA con `deploy/RUNBOOK.md#`, y la forma «...instrucción. Ver deploy/RUNBOOK.md#x»
—que ya usaba otra alerta— nunca se verificaba. Se ensanchó el patrón y ahora falla por los dos
lados: ancla inventada, y sección borrada del runbook. Los dos sabotajes, ejecutados.

Es el mismo hallazgo que el resto de estos días: una comprobación que contesta con seguridad sobre
algo que no mira.

**2026-08-31 (bis) · A60 CERRADO — y la regla que proponía esta misma nota era incorrecta.**

Un comando `entregado` que nunca reporta se quedaba así **para siempre**: `terminado` lo estampa el
reporte del agente, y si el agente se murió a mitad ese reporte no llega nunca. La fila quedaba
indistinguible de un comando que está corriendo ahora mismo.

La nota de A60 proponía dos caminos: un estado nuevo, o «una regla sobre `entregado + timeout +
margen`». **Se hizo el primero y el segundo resultó estar mal**, y descubrir por qué fue el trabajo
real del cabo.

El agente ejecuta la tanda **en orden y de a uno**, reportando cada resultado antes de pasar al
siguiente, y una tanda trae hasta diez comandos de hasta diez minutos cada uno. Así que el último
de una tanda espera a los nueve de adelante **antes de que su propio timeout empiece siquiera a
correr**: puede estar legítimamente `entregado` casi cien minutos sin que nada esté mal. Con la
regla propuesta, ese comando se dibujaría muerto mientras corre.

**Y ése es el error caro de los dos.** Un comando vivo marcado perdido manda a alguien a
relanzarlo —dos veces el mismo `systemctl`, dos veces el mismo borrado—. Uno perdido marcado tarde
sólo se ve tarde. Así que la cota es conservadora por construcción: `ComandosPorEntregaMax ×
ComandoTimeoutMax + MargenDeReporte`. Nunca puede matar a uno vivo. **Corregido el 2026-09-26 (A131·T10, #682): sí podía.** La cuenta suponía que todo lo que atiende el agente está acotado por el timeout de un comando, y `musubi:shell` no lo está: el agente atiende la shell bloqueando la sesión entera, así que su fila y lo que viajó detrás esperan hasta `ShellVidaMax` (2 h). Entre los 102 y los 120 minutos de una shell viva, la bitácora y la cronología dibujaban `perdido` la fila del canal y el comando de atrás. La cota ahora es la peor tanda real —una shell y nueve comandos, más las esperas del agente—: 3 h 32 min 43 s.

**Lo que NO se hizo, y está anotado en el código, no olvidado.** Como el agente reporta de a uno,
los comandos que siguen `entregado` en una máquina son exactamente los que faltan, y los creados
antes que uno son los que tiene por delante. Esa cota decaería sola y sería mucho más fina. Pide
contexto de la máquina entera, y `EstadoActual` es un método de UN comando con tres llamadores,
dos de los cuales no tienen la lista. Se prefirió la cota gruesa y correcta antes que el refactor.

**Se derivó, no se guardó**, igual que `Vencido` y que el «en línea» de un dispositivo: una columna
de estado que hay que ir a actualizar miente en cuanto nadie la actualiza. Y `entregado` sin fecha
de entrega —las filas anteriores a que el campo existiera— **no** se dibuja perdido: un dato
ausente no es un cero, que es la regla que gobierna el track entero desde S4.

De paso se unificó `maxComandosPorLatido`, que estaba definido en el transporte y ahora sale del
dominio: la cota depende de él, así que dos definiciones se habrían desincronizado y vuelto la
derivación incorrecta EN SILENCIO.

Tres guardas, con sus tres sabotajes ejecutados —sacar la rama del embudo, poner la regla obvia, y
sacar la guarda del agujero de datos— y el archivo restaurado idéntico al respaldo. La prueba de la
tanda larga existe exactamente por el error que casi se comete.

**2026-08-31 · EL MOTOR DE POLÍTICAS ESTABA VACÍO, Y ESO TAPABA DOS BICHOS.**

Se cerró **A64 en producción** —`kernelos-pc` pasó a `davantis-1`, y los tres nombres (Musubi,
tailscale, quien la usa) dicen por fin lo mismo— y se sacó **`davantis-admin`**, que era una
credencial de admin VIVA cuyo valor en claro no controlaba nadie. En su lugar quedó
`davantis-consola`, con el token en un archivo modo 600 y `MUSUBI_TOKEN_FILE` en el perfil.

Pero lo que importa del día es otra cosa. **El motor de políticas llevaba desde S10 desplegado,
validado, con cooldown persistido y métrica propia — y sin UNA SOLA REGLA configurada.** El
`acciones=0` de cada barrido lo venía diciendo hace meses. Al poner la primera política real y
hacerla disparar, aparecieron dos fallas que ninguna de las dos mitades habría mostrado sola.

**Uno · el scrape descartaba la única métrica que el empuje no lleva.** El job `musubi` tenía
`metric_relabel_configs` sobre `musubi_fleet_.*`, con buen motivo: la telemetría de flota llega
además por OTLP y con las dos series cada alerta salía duplicada (medido: 5 alertas, 10 avisos).
Pero `musubi_fleet_policy_actions_total` es la ÚNICA de esa familia con un solo productor —sale
del scrape y el empuje no la lleva— y la regla ancha la barría. `PoliticaQueNoCura` y
`PoliticaSinPermiso` **no podían dispararse nunca**, ni con políticas configuradas y actuando.

En este mismo archivo eso figuraba explicado: «no tienen series porque no hay ninguna política
configurada. Verificado, no supuesto». **Era cierto y tapaba lo de abajo.** Dos causas apiladas, y
la de arriba alcanzaba para cerrar la pregunta. Sólo se vio haciendo las dos mitades: configurar
la política Y verla disparar. Con una sola, la conclusión hubiera sido «ahora sí anda» o «sigue
sin haber políticas».

**Dos · la serie nacía en la primera acción y moría en cada reinicio.** `politicaStats` declara
desde S10 que se emite aunque valga cero, «porque el silencio y el cero no son lo mismo». El
código nunca lo hizo: el mapa nacía vacío y `renderPoliticas` cortaba. Las dos alertas son
`increase(...)`, y un `increase()` sobre una serie ausente no devuelve nada — o sea que no podían
distinguir «no actuó» de «el cerebro dejó de exportar», que es la distinción entera por la que ese
comentario existe. Se vio al reiniciar después de configurar la primera política: la serie que
acababa de aparecer desapareció, sin log, sin nada.

**EL PATRÓN DEL DÍA, Y ES INCÓMODO: las tres cosas estaban DOCUMENTADAS BIEN y el código hacía
otra cosa.** El comentario de `prometheus.yml` decía `musubi_fleet_device_.*` mientras la regla
decía `musubi_fleet_.*`. El de `politicaStats` prometía emitir en cero mientras el render cortaba.
Y este archivo explicaba la falta de series con una razón verdadera que tapaba la real. Nadie
mintió; nadie comparó. **Cuando un comentario y su código discrepan, el comentario suele ser el
que tenía razón** — es lo que alguien pensó despacio; el código es lo que salió apurado.

**A65 CERRADO — `musubi-tool.sh` ya dice con qué credencial habló.** `MUSUBI_TOKEN` le gana a
`MUSUBI_TOKEN_FILE` (correcto: una variable es una decisión más reciente) pero lo hacía en
silencio, así que una variable a medio setear de hace media hora le ganaba al archivo recién
creado y el archivo no se abría ni una vez. Costó cuatro intentos con el YAML, el hash, la ruta,
el proceso y la recarga todos verificados correctos: la causa estaba en el shell, el único lugar
donde nadie miró porque nada apuntaba ahí. Ahora avisa cuando las dos fuentes están puestas, y un
401 dice qué credencial usó, cuántos caracteres tenía, y nombra la ventana de recarga de 10 s
—que era la causa más probable y no figuraba en el mensaje viejo—. Probado contra los cuatro
caminos, incluido el feliz.

**A66 CERRADO — el informe de un rename declara lo que NO puede ver.** Enumeraba `principals.yaml`
y `config.yaml`, y con eso se leía como exhaustivo. No lo era: `device` es también una etiqueta de
Prometheus, donde el nombre viejo no se migra ni se borra —sus series quedan huérfanas, las nuevas
arrancan sin historia— y una alerta que filtre por el viejo no falla: deja de disparar. El cerebro
no puede comprobarlo (le EMPUJA métricas, no le consulta), así que **declara el hecho en vez de
inventarse una verificación que no puede hacer**. Un informe que calla lo que no mira se lee como
si lo hubiera mirado.

**LOS ERRORES PROPIOS, que fueron tres.** Se dio un `sed -i` sobre un archivo bind-montado en
podman: `sed -i` no edita, REEMPLAZA —cambia el inodo— y el contenedor quedó mirando el archivo
anterior, que ya no tenía nombre. Peor: la recarga contestó `200`, honesta y perfectamente inútil,
porque Prometheus releyó con éxito el archivo equivocado. (`install`, que usa `preparar.sh`, SÍ
conserva el inodo: se midió antes de acusarlo.) Se le echó la culpa a una carrera con la recarga
de 10 s cuando la recarga había funcionado bien desde el principio. Y se puso un bloque de
RESULTADOS dentro de un recuadro de código, que se ejecutó como si fueran comandos.

**2026-08-30 (7) · LA VERSIÓN SE DERIVA, NO SE TIPEA — y el que numeraba mal era yo.**

El redespliegue imprimió `de: 0.115.0-reparto.cc2ae9c` → `a: 0.133.0-rename.7219b3e`, que se lee
como un salto de dieciocho versiones o como un rollback, según de qué lado se mire. No era ninguna
de las dos: **era el mismo tronco**. La otra sesión leía el archivo `VERSION` del repo (0.115.0) y
le ponía el sufijo de su track; yo venía inventando números a mano —0.127, 0.128, 0.130, 0.133—
durante seis despliegues seguidos.

**El que estaba mal era yo**, y lo confirmé mirando el binario respaldado antes de acusar a nadie:
el que decía `0.115.0` tenía adentro la cronología, el contexto, la búsqueda por frase y la
migración 41. El código era actual; el número, mío.

**Y ESO NO ES COSMÉTICO.** El `de:`/`a:` del script de redespliegue es el ÚNICO registro de qué
estuvo corriendo —no hay tabla que lo guarde— y hoy fue exactamente lo que permitió descubrir que
dos sesiones se estaban pisando los binarios. Con dos esquemas de numeración conviviendo, ese
aviso pasa a mentir: un rollback real se ve igual que un choque de convenciones.

`deploy/construir.sh` deriva la versión de dos cosas que no se pueden discutir: el archivo
`VERSION` y el commit. Y agrega **`-sucio`** cuando el árbol tiene cambios sin commitear — no lo
prohíbe (a veces hace falta probar algo rápido) pero lo DECLARA, porque un binario construido de
un árbol sucio no se puede reconstruir después: el commit que anuncia no es el código que corre.
Hoy la etiqueta ajena se pudo auditar justamente porque su commit existía.

**No se redesplegó para corregir la etiqueta**: el código que corre es el mismo commit, y reiniciar
el cerebro por un número sería pagar una indisponibilidad por cosmética. Se corrige solo en el
próximo.

**2026-08-30 (6) · A64 CERRADO — renombrar una máquina existe, y avisa lo que va a cambiar.**

Se abrió hoy porque `kernelos-pc` (Musubi), `davantis-1` (tailscale) y «Davantis» (quien la usa)
son el mismo equipo, y esa divergencia hizo que un diagnóstico se corriera en la máquina
equivocada. Hasta ahora renombrar no existía: había que dar de baja y volver a enrolar, lo que da
un id NUEVO — la máquina aparece vacía y su bitácora, sus sesiones y sus servicios quedan colgando
de un device revocado con otro nombre. **Cambiar un nombre costaba el historial entero.**

**Y AL IR A DISEÑARLO APARECIÓ LO QUE IMPORTABA DE VERDAD: renombrar NO es cosmético, es un cambio
de autorización disfrazado.** Tres cosas de este repo indexan por NOMBRE y ninguna por id:

	tieneGrant        → las concesiones de capacidad de `principals.yaml`
	argvPermitido     → la allowlist de comandos por máquina (`exec_allow`)
	Politica.Alcanza  → a qué máquinas alcanza una política (`config.yaml`)

Un rename puede sacarle `exec` a alguien, dárselo, o meter una máquina adentro del alcance de una
política que la va a tocar sola. Todo en silencio, con el síntoma apareciendo días después como
«esto dejó de andar».

- **NO RENOMBRA EN EL PRIMER LLAMADO.** Informa y se planta. Es la misma forma que tiene todo lo
  caro de este track: el default de «no lo pensé» es que no pase nada.
- **INFORMA LAS DOS DIRECCIONES.** Lo que va a dejar de alcanzarla (quien nombra el nombre viejo)
  y —el sentido que a nadie se le ocurre mirar— **lo que la máquina va a HEREDAR**: si algo ya
  nombraba el nombre nuevo, la renombrada se queda con esa autorización sin que nadie se la haya
  dado.
- **EL COMODÍN NO SE LISTA.** Una concesión sobre todas las máquinas sobrevive a cualquier rename;
  listarla sería ruido que tapa lo que sí se rompe.
- **LA ALLOWLIST VA APARTE DE LAS CONCESIONES** porque se pierden distinto: quedarse sin concesión
  niega el acceso, que es ruidoso y se nota; quedarse sin entrada de `exec_allow` con la SECCIÓN
  presente deniega TODO comando por el paso 4 de `argvPermitido` — igual de silencioso y mucho más
  confuso.
- **NO EDITA `principals.yaml`.** Eso sería el cerebro cambiando la credencial de una persona, y
  las concesiones se escriben a mano a propósito (B3). Lo que sí hace es decir exactamente qué
  editar y dónde.
- **QUEDA EN EL LOG DEL CEREBRO** con las dos puntas: un rename cambia una columna y no deja
  rastro en ninguna tabla, así que sin esa línea la pregunta «¿por qué esta máquina se llama
  distinto?» no tiene respuesta en ningún lado.

De paso entró `fleet.NombreDeDeviceValido`: el nombre viaja a etiquetas de Prometheus, a los
selectores de `principals.yaml` y a cada línea de log, así que no puede llevar control, comas ni
comillas. **NO se aplica en el alta todavía** —`ValidarAlta` sólo exige que no esté vacío— y eso
está dicho en el propio comentario: apretarlo ahí exige mirar qué hay enrolado antes de empezar a
rechazar, y no se hace de rebote.

**Siete sabotajes.** Y una lección del MÉTODO, repetida: la tanda se pasó del tiempo y dejó uno
aplicado en el árbol. Esta vez lo verifiqué a propósito antes de seguir —`diff` contra los
respaldos— en vez de que lo cazara el test siguiente por un motivo que no tenía nada que ver.
La segunda tanda corrió en segundo plano y terminó con esa verificación adentro del script.

**2026-08-30 (5) · A63 CERRADO — la causa no era la red: era una ventana que estorbaba.**

`gio` llevaba TRES DÍAS fuera de la flota. La máquina estaba viva —ping en 2,9 ms, tailscale la
veía, puerto 22 abierto—, así que lo muerto era el agente. Y el motivo estaba en una sola línea:

    LastTaskResult 3221225786  =  0xC000013A  =  STATUS_CONTROL_C_EXIT

**Alguien cerró la consola negra porque molestaba.** No se apagó la máquina, no falló la red, y no
fue NordVPN —que sólo afecta a la OTRA Windows, algo que yo había supuesto mal y corregí al ir a
mirar—.

**UNA PIEZA DE INFRAESTRUCTURA QUE VIVE DENTRO DE UNA VENTANA MOLESTA SE APAGA SOLA**, tarde o
temprano. Eso no es comodidad: es un modo de falla, y llevaba tres días activo sin que nadie
supiera por qué. El instalador ahora trae `-Oculto` y las dos Windows ya corren así.

**LA FORMA OBVIA DE OCULTARLA ERA LA EQUIVOCADA.** `-AlArranque` también esconde la ventana, y de
paso sobrevive al cierre de sesión — pero corre como SYSTEM, o sea en la SESIÓN 0, y ahí no hay a
quién dibujarle: `puede_preguntar` pasa a false y todo el eje de consentimiento de A57 se apaga en
esa máquina. Esconder una ventana no puede costar la capacidad de preguntarle a la persona. Con
`-Oculto` el agente sigue siendo el usuario, en su sesión.

**Y EL DETALLE QUE HABRÍA CONVERTIDO EL ARREGLO EN UNA REGRESIÓN SILENCIOSA**: el tercer argumento
del `Run` del lanzador. Con `False`, el `.vbs` arranca el agente y sale, la tarea se da por
CUMPLIDA en el acto, y el `-RestartCount 999` deja de protegerla — si el agente muere, nadie lo
levanta. La ventana desaparece (lo que se ve) y la red de contención también (lo que no). Va con
`True`.

**LO QUE QUEDA Y SE ACEPTA, dicho para no volver a discutirlo:** los 11.007 comandos vencidos de
`gio` siguen en su bitácora. Podarlos es borrar auditoría, y el daño real está acotado —la
cronología es por VENTANA, así que sólo los ve quien mire el 28 y el 29 de agosto—. Se quedan.

Y el agente sigue muriendo al cerrar sesión: eso es lo que `-AlArranque` arregla, con su costo, y
es una decisión que hoy no hace falta tomar.

**2026-08-30 (4) · A36 CERRADO — y en el camino apareció una alerta que NO PODÍA DISPARARSE.**

A36 decía «no hay regla de alerta ni target de scrape» y hacía falta un `blackbox_exporter`. Eso
quedó viejo: el inventario de servicios (S12) llegó después, el agente enumera los dos
contenedores del relay solos, y `ServicioCaido` ya avisa si el proceso muere. **Media pieza estaba
puesta y nadie lo había mirado.**

Lo que faltaba era la otra mitad, la que rompe de verdad: **un contenedor levantado que no acepta
conexiones**. Para `musubi_fleet_service_up` eso se ve idéntico a sano —es exactamente la
distinción que motivó la fase 4— hasta que alguien no puede abrir una pantalla, que era el síntoma
anotado.

- **`reportar-relay.py`**, con el molde de `reportar-bot.py`: abre los tres puertos TCP del relay
  y reporta por `/fleet/service-health`. Sin pieza nueva: reusa el camino que la fase 4 ya dejó
  desplegado.
- **SERVICIO PROPIO Y NO EL DEL CONTENEDOR.** Reportar sobre `musubi-rustdesk-hbbs` lo pondría a
  pelear con el AGENTE por la misma fila, y la salud la decidiría una carrera entre dos
  reportantes. `relay-rustdesk` significa otra cosa —«responde en sus puertos»— y son dos
  preguntas distintas.
- **EL UDP NO SE PRUEBA.** Sin handshake no hay forma de distinguir «llegó y nadie contestó» de
  «se perdió el paquete», y una medición que no distingue esas dos cosas es ruido con forma de dato.

**Y ACÁ APARECIÓ LO GRUESO.** Al verificar la cadena completa, el dato estaba guardado
(`latencia_p95_ms: 1`) y la serie NO existía en Prometheus. La causa: **el receptor OTLP le agrega
la unidad canónica al nombre** cuando el nombre no termina en ella, así que
`musubi_fleet_service_latency_p95_ms` con `Unit: "ms"` entra como
`musubi_fleet_service_latency_p95_ms_milliseconds` — y `ServicioLento`, que consulta el nombre
declarado, **no podía dispararse nunca**.

Estuvo escondido porque DOS omisiones se tapaban entre sí: las reglas de la fase 4 no estaban
desplegadas *y* ningún servicio reportaba latencia todavía. Con cualquiera de las dos presente el
síntoma seguía siendo silencio, que se ve igual que «todo bien». Y este camino **no tiene otra
red**: el scrape de `/metrics` descarta `musubi_fleet_.*` a propósito —para que cada dato tenga un
solo productor—, así que una serie mal nombrada en el empuje no existe en ningún lado.

**Y NO ERA LA PRIMERA VEZ.** En el TSDB quedó `musubi_fleet_device_cpus_bytes`, un fantasma sin
muestras: un binario anterior declaraba la CANTIDAD DE NÚCLEOS con unidad `By`. Se arregló en
algún momento sin que nadie escribiera por qué — el mecanismo se descubrió, se corrigió y se
olvidó. Por eso ahora es una prueba y no un comentario:
`TestNingunaSerieCambiaDeNombreAlEntrarPorOTLP` recorre las 26 series y exige que la unidad esté
vacía o que el nombre ya termine en su forma canónica.

**La prueba se negó a suponer**: al escribirla marcó dos unidades que yo no había mapeado (`%` y
`Cel`) en vez de dejarlas pasar. Las dos se verificaron CONTRA EL PROMETHEUS DE PRODUCCIÓN antes de
darlas por buenas.

**2026-08-30 (3) · A62 — la cola de un dispositivo ya no crece sin techo. Lo pidió una medición.**

Al ir a mirar por qué el agente de `gio` no levantaba su cola, el número no era el que yo había
dicho: **11.007 comandos pendientes**, no cien. Encolados entre el 28 a las 08:33 y el 29 a las
19:06 —treinta y cuatro horas a cinco por minuto— contra una máquina que llevaba dos días sin
latir. El lazo paró solo; no había nada que apagar.

**NO EXPLOTÓ NADA, Y ESO ERA SUERTE DE DISEÑO.** F10 vence todo lo que pasa de quince minutos
antes de entregarlo, así que ni uno se habría ejecutado cuando la máquina volviera. Pero eso es
una consecuencia, no un límite: `EncolarComando` aceptaba lo que le dieran, la tabla crecía sin
tope y la bitácora de esa máquina quedaba ilegible para siempre. **El día que el lazo corra contra
una máquina VIVA, lo que se acumula sí se ejecuta.**

- **EL TECHO VA EN `EncolarComando` Y NO EN LA TOOL**, porque ésa es la única puerta de escritura:
  la comparten el exec, la pantalla, la shell y el motor de políticas. Un techo en una sola de las
  cuatro es un techo que se esquiva por las otras tres.
- **SE CUENTA SÓLO LO QUE TODAVÍA PODRÍA EJECUTARSE**, y ésa es la parte que hay que pensar. Si
  contara todo lo pendiente, una máquina que estuvo caída un día quedaría bloqueada PARA SIEMPRE
  —sus miles de filas muertas ocupando el cupo— y destrabarla exigiría borrar bitácora, que es
  justo lo que este repo no hace. Lo vencido no es presión de cola: es historia.
- **DE PASO ES UN FRENO DE RITMO**: cincuenta dentro de cualquier ventana de quince minutos. El
  lazo de `gio` iba a setenta y cinco por ventana, así que habría rebotado a los cincuenta incluso
  contra una máquina viva.
- **«COLA LLENA» NO ES UN ARGUMENTO INVÁLIDO.** Devolverlo como tal manda a la persona a corregir
  su comando cuando el problema es la MÁQUINA: el mismo argv sobre otro host entra sin chistar. El
  mensaje dice qué mirar y con qué tool.

**Tres sabotajes.** Uno no compiló la primera vez —variable sin usar— y no probaba nada hasta
rehacerlo. Y una prueba mía mentía sobre lo que simulaba: encolaba el «pasado» de una máquina
caída con todas las marcas de tiempo IGUALES, y así cada comando ve a los otros como frescos y el
techo salta con razón. Una acumulación real viene repartida en el tiempo, y así quedó.

**2026-08-30 (2) · A59 CERRADO — la cronología ya puede decir qué lo hizo una regla.**

Se abrió esta mañana, escribiendo S13: una política y una persona escriben en `device_commands`
con la MISMA forma, y la diferencia se leía del nombre del principal. En una línea de tiempo eso
importa: «auto-heal reinició nginx cuarenta veces» y «alguien llamado auto-heal lo reinició
cuarenta veces» son dos relatos distintos, y sólo uno es cierto.

- **SE GUARDA, NO SE DERIVA** (migración 41, `device_commands.origen`). Derivarlo del nombre del
  principal contra `config.yaml` sería lo barato y sería falso: las políticas se agregan y se
  sacan, así que un comando de hace tres meses disparado por un principal que hoy ya no es una
  política se etiquetaría como manual. El resto del dominio deriva lo que sigue siendo cierto
  ahora —que una sesión venció, que un comando expiró— y guarda lo que OCURRIÓ. Ésta es de las
  segundas.
- **EL DEFAULT `''` SIGNIFICA «NO SE SABE» Y NO «PERSONA».** Es el cero mentiroso de A39 llevado al
  origen: rellenar las filas viejas con `persona` haría que cada disparo automático anterior a la
  migración figure como una acción humana. En la cronología de una máquina eso es atribuirle a
  alguien algo que no hizo. Un backfill por nombre de principal tampoco sirve: reproduciría la
  convención que la columna viene a reemplazar.
- **`automatico` ES LISTA BLANCA**: lo desconocido no es automático **y tampoco es manual**. Las dos
  superficies lo emiten en null, que es la única forma de que un panel pueda dibujar la diferencia.
- **LAS DOS SUPERFICIES, otra vez** (A39): la bitácora y la cronología leen la misma tabla y no
  pueden contar dos historias.

**Ocho sabotajes, y tres enseñaron lo mismo que ya había enseñado el día**: probar el CABLEADO y no
el campo. Sembrar el comando a mano con `Origen: politica` puesto verifica que el campo viaja, no
que alguien lo setea donde tiene que setearlo — así que el sabotaje de quitarle el origen al motor
de políticas quedaba verde. La verificación se movió al test que ya recorría el camino entero
(`TestLaAccionDeUnaPoliticaQuedaEnLaMismaBitacoraQueLasPersonas`), y el control de `persona` pasó a
entrar por `musubi_fleet_exec` en vez de por el motor.

**Y un tropiezo del método, no del código**: la tanda de sabotajes se pasó del tiempo ANTES de
restaurar el último, así que quedó aplicado en el árbol. Lo cazó el test siguiente, que falló por
un motivo que no tenía nada que ver con lo que estaba probando. Un sabotaje que no se revierte es
un bug introducido a mano.

**2026-08-30 · FASE 5 · S14 — EL CRUCE: la flota le pregunta a la memoria.**

S13 contesta qué HIZO Musubi en una máquina. Esto contesta qué SABÍA — y cruzarlas es lo único de
todo el track que ningún panel del mercado puede dar, porque ninguno tiene al lado la memoria del
equipo y su código.

- **CORRELACIÓN, NO CAUSA, y no es una advertencia legal: es el diseño.** Lo tentador es que
  conteste «anda lenta PORQUE el martes se desplegó X». Lo haría ADIVINANDO, y una causa adivinada
  con aire de certeza es peor que no decir nada: manda a alguien a arreglar lo que no está roto y,
  la segunda vez que acierta, se le empieza a creer. Junta los hechos y declara cómo los enlazó.
- **LOS DOS ENLACES NO SE MEZCLAN, y el fuerte gana.** `termino` es que el texto NOMBRA la máquina
  o uno de sus servicios; `ventana` es que sólo coincide en el tiempo. Presentados iguales,
  cualquier coincidencia temporal se lee como una pista. Cuando una nota entra por las dos vías se
  conserva el fuerte: al revés perdería justo el peso que la hace útil.
- **LOS TÉRMINOS SALEN DEL INVENTARIO, no del texto de los comandos.** Sacar palabras del argv
  parece obvio y sobre datos reales produce basura —`cmd`, `type`, `/c`, una ruta de Windows—.
  Salen el nombre de la máquina y sus servicios: pocos, exactos, explicables. Un término que no
  sirve pasa a ser un problema de inventario, que sí se arregla.
- **LOS TÉRMINOS SON INFORMACIÓN Y SE COMPUERTAN.** Decir «busqué postgres en esta máquina» es
  decir que ahí corre un postgres, que es lo que `metrics` protege. Sin esa capacidad no se arman,
  y la respuesta marca `servicios_ocultos` en vez de devolver una lista corta que se leería como
  «esta máquina no corre nada».
- **LA MEMORIA SE LEE EN EL PROYECTO DE LA MÁQUINA**, no en el alcance de quien pregunta. Un
  `read: all` que usara SU alcance traería notas de otro tenant: no sería una fuga —puede verlas
  por otra puerta— pero sí una RESPUESTA FALSA, con el sello de una herramienta que dice haber
  correlacionado.
- **LA MURALLA 2 VALE TAMBIÉN POR ESTA PUERTA.** El predicado canónico lo cumplen nueve consultas
  de recall; ésta es la décima y la PRIMERA QUE LLEGA DESDE FUERA DEL RECALL, que es por donde una
  muralla se rodea sin querer.
- **LA COMPUERTA Y LA RESOLUCIÓN DE MÁQUINA SE EXTRAJERON de S13**, no se copiaron. Una compuerta
  duplicada es la peor duplicación posible acá: la copia que se queda vieja es la del camino que se
  usa menos, y «quedarse vieja» significa mostrarle a alguien un plano que no le corresponde.

**LAS FECHAS, QUE ES DONDE ESTO SE ROMPE EN SILENCIO (A61).** En la misma base conviven dos
formatos: la flota escribe RFC3339 desde Go y la memoria deja que SQLite ponga `CURRENT_TIMESTAMP`.
Comparar con el equivocado NO da error: da vacío, y ese vacío se lee como «no había nada escrito
ese día». Y hay una trampa arriba de la trampa: **el driver convierte al LEER y no al COMPARAR**
—`modernc.org/sqlite` devuelve RFC3339 sobre una columna `DATETIME` aunque los bytes no lo estén—,
así que mirar lo que vuelve en Go lleva a la conclusión equivocada sobre cómo comparar.

**18 SABOTAJES, Y LOS TRES QUE NO ROMPIERON FUERON PRUEBAS MÍAS DEMASIADO FLOJAS.** No código
débil: verificación débil, que es peor porque no se nota.

- Comparar la ventana en RFC3339 quedaba verde con una ventana de 24 h, porque a esa escala
  **manda la fecha y no la hora**. La guarda se rehízo con la hora FIJADA y una ventana del mismo
  día.
- Sacar el predicado de visibilidad quedaba verde porque **ninguna prueba sembraba una observación
  tapada**.
- Contar el mínimo de un término en bytes quedaba verde porque elegí «año»: 4 bytes y 3 runas,
  que pasa contando de las dos formas. Con «ño» las dos cuentas se separan.

**2026-08-29 (8) · FASE 5 ARRANCA — S13, la cronología: qué le pasó a UNA máquina, en UNA ventana.**

Las tres bitácoras contestan «lo último que pasó en este plano». Ninguna contesta la pregunta que
alguien hace de verdad cuando algo anda mal, que es **«¿qué le pasó a esta máquina?»** — y hoy eso
se responde llamando a tres tools y ordenando a mano, o sea que no se responde. Al cruzarlas a mano
se pierde justo lo que importa: ver que la sesión de shell de las 14:02 y el comando de las 14:03
son la misma historia.

Es la FUNDACIÓN de la fase 5 y no su final. Correlacionar «desde el martes anda lenta» con algo
exige, primero, poder listar qué pasó el martes; lo que se cruza con la memoria y con el grafo de
código se apoya en esto.

- **SÓLO TABLAS APPEND-ONLY.** La tentación es armarla con todo lo que tenga fecha: `last_seen`,
  `last_report`, `last_fired`. Ésas guardan el ÚLTIMO valor, así que una política que disparó
  cuarenta veces el martes saldría como UNA línea con la hora de la última — y la cronología
  mostraría, con toda confianza, un martes tranquilo. **Un renglón que resume cuarenta es peor que
  un renglón ausente: el ausente se nota.** Las políticas SÍ están igual, porque su acción se
  encola en la misma bitácora que la de una persona (I16).
- **LA COMPUERTA VIAJA CON EL HECHO, no con la consulta.** Las tres fuentes tienen tres compuertas
  (`exec`, `screen:view`, `shell`). Compuertar la lista entera con UNA falla en las DOS
  direcciones: con la más laxa le muestra a alguien con `exec` quién tuvo un prompt; con la más
  estricta le esconde sus propios comandos a quien puede correrlos.
- **EL TIPO LO DECIDE LO QUE EL HECHO REVELA, no la tabla.** Una fila de `device_commands` cuyo
  argv es `musubi:pantalla` revela que alguien miró una pantalla: pide `screen:view`.
- **EL DEFAULT ES NO MOSTRAR.** Una operación interna que este cerebro no conoce no se le muestra a
  nadie, ni al que tenga todo, y se cuenta aparte. Si el default fuera `exec`, una operación nueva
  aparecería ante todo el que pueda ejecutar antes de que nadie decida quién puede verla. Ese
  fail-closed sería correcto Y SILENCIOSO, así que lo rompe una prueba que **lee el fuente**: toda
  `"musubi:*"` que el cerebro o el agente nombren tiene que estar clasificada. Se lee el fuente y
  no una lista declarada porque una lista declarada es justo lo que alguien se olvida de actualizar.
- **SIN NINGÚN PLANO VISIBLE SE EXPLICA, no se devuelve vacío**, y es lo contrario de lo que hacen
  las otras cuatro lecturas de flota. Una lista vacía en una LÍNEA DE TIEMPO se lee como una
  conclusión —«no pasó nada en esa máquina»—, no como una ausencia de datos.
- **`no_visto` VIAJA SIEMPRE**, también en una respuesta llena: no hay serie temporal (B5), ni logs
  del host, ni historial de salud de servicios, ni contenido de sesiones. Un registro que no aclara
  contra qué NO protege es peor que ninguno, porque alguien deja de buscar el de verdad.

**EL BUG QUE ENCONTRÓ EL CONTROL POSITIVO, Y NO LA ASERCIÓN DE FUGA.** El barrido de aislamiento
exige dos cosas: que el atacante NO vea el marcador ajeno y que el admin federado SÍ lo vea. Lo
primero pasó de una; lo segundo falló, y ahí estaba el bug: las fechas se guardan en RFC3339 **sin
fracción de segundo**, así que una ventana que termina «ahora» —`22:29:58.7`— se formatea como
`22:29:58`, y con el borde superior abierto **el comando encolado en ese mismo segundo queda
afuera**. El síntoma es el que más engaña de todos: alguien reinicia un servicio, entra a mirar y ve
la cronología vacía. Ahora las dos puntas se redondean hacia AFUERA, y una punta sin fracción no se
mueve — así el mosaico de ventanas consecutivas sigue sin contar dos veces el hecho del borde.

**Y una consecuencia del arreglo que valía por sí sola**: la comparación léxica de fechas era una
COSTUMBRE, no una regla. Dos consultas que ya existían dependían de que todo estuviera guardado en
UTC —el vencimiento de la cola y la poda de salidas— y funcionaban porque en producción nadie pasa
una fecha propia. Los cinco INSERT de flota ahora normalizan con `.UTC()`: la garantía pasó a ser
por construcción y no por suerte.

**Otras dos cosas que este slice ordenó de paso:** el saneo del argv de pantalla estaba escrito en
la tool de la bitácora y la cronología habría sido la segunda copia —y la copia que se queda vieja
es siempre la del camino que se usa menos—, así que bajó al dominio (`fleet.ArgvDeBitacora`) y se
aplica al CONSTRUIR el hecho, donde ninguna superficie futura puede olvidarse de llamarlo. Y los
nombres de las operaciones internas (`musubi:pantalla` y las otras tres) bajaron con él: estaban
como literales sueltos en tres paquetes.

**El barrido de aislamiento también mejoró**: `respText` abortaba el test ante un `RpcError`, lo que
dejaba fuera del barrido a toda tool que le NIEGUE el pedido al atacante en vez de devolverle una
lista vacía — o sea que la conducta mejor era la que no se podía verificar. Ahora el error también
se revisa contra el marcador, porque un mensaje que nombrara el dato ajeno filtraría igual que una
fila.

**22 sabotajes ejecutados.** Dos no rompieron a la primera: uno porque la normalización de la
ventana está en DOS capas y la prueba sólo cubría una (se agregó la que faltaba, en el motor), y
otros dos porque el sabotaje **no compilaba**, que no prueba nada — se rehicieron para que
compilaran y fuera la prueba la que fallara.

**Y UN HALLAZGO QUE NO SALIÓ DE NINGUNA PRUEBA, SINO DE USAR LA TOOL CONTRA LA FLOTA REAL.** La
primera cronología de una máquina Windows devolvió cincuenta comandos, todos en `pendiente`,
encolados **diez horas antes** — con una vida máxima de quince minutos. La causa: `expirado` se
estampa en UN solo lugar, adentro de `TomarComandos`, o sea **cuando el agente viene a pedir su
cola**. Si el agente no vuelve, nadie estampa nada.

Es la regla que este repo aplica en todos lados —«una columna de estado que hay que ir a actualizar
miente en cuanto nadie la actualiza»— y que las dos clases de sesión ya respetaban. Los comandos se
habían quedado afuera. Peor: **`Comando.Vencido` YA EXISTÍA, escrita y probada desde S5, y no la
llamaba nadie** — el mismo patrón de A58, capacidad construida e inalcanzable.

Se cableó por `EstadoActual` en **las dos** superficies, que es la lección de A39: una guarda sobre
una sola deja la otra mintiendo. Y ahí hubo un segundo error mío que atrapó justo esa prueba: puse
la derivación en la fila de la bitácora y `conResultado` la pisaba con el estado crudo dos líneas
después, así que el arreglo era **código muerto**. La prueba que compara las dos superficies lo
encontró; leer el diff, no.

**LO QUE ESTE SLICE DEJA ABIERTO, y hay que decirlo:** la bitácora no distingue el origen automático
del manual. Una política y una persona escriben con la misma forma y la diferencia se lee del nombre
del principal, por convención. Registrado como **A59**.

**2026-08-29 (7) · A57 CERRADO — `pide` ya puede preguntar, y el eje de consentimiento se usa entero.**

Faltaba el transporte, no la política: el latido va cada 30 s y el diálogo espera 60, así que una
respuesta tarda hasta minuto y medio. **Bloquear la llamada habría puesto un timeout de red en el
camino de una decisión humana**, donde el vencimiento significa otra cosa. Se partió en dos.

- **Un `pide` devuelve la espera y NO una contraseña.** El pedido crea la sesión en
  `esperando_permiso`, encola la pregunta y devuelve el id. **No se acuña nada todavía**: una
  credencial que existe se puede filtrar aunque nadie la use, y no se sabe si van a decir que sí.
  El operador vuelve y recibe la contraseña —o el motivo—.
- **Preguntar dos veces no está permitido.** Si ya hay una espera en curso se informa, no se
  repregunta: dos ventanas encima de la misma persona por el mismo pedido es cómo se le enseña a
  alguien a apretar «permitir» sin leer. Y una espera VENCIDA no bloquea las siguientes.
- **El permiso no es la credencial.** La vuelta pasa otra vez por toda la compuerta de
  capacidades: entre que se concedió y que se pide la contraseña pueden haber revocado la máquina,
  y el permiso del usuario no vale como autorización del sistema.
- **La respuesta viaja en stdout y no en el código de salida.** Un exit distinto de cero se lee
  como «el comando falló», y «el usuario dijo que no» NO es una falla: es el sistema haciendo lo
  que se le pidió. Con prefijo fijo, para que una salida inesperada no se interprete como respuesta.
- **Los TRES «no» se distinguen y cada uno dice qué hacer**: `negada` es una decisión que hay que
  respetar; `sin_respuesta` dice que esa máquina quizás no debería estar en `pide`; `no_se_pudo`
  que le falta software o le sobra aislamiento. Viven en **columna propia** (migración 40) y no en
  el texto de `error`, porque metidos en un texto libre la diferencia sobrevive exactamente hasta
  que alguien mejora la redacción del mensaje.
- **Una máquina no puede contestar por otra**, y la defensa es doble: la puerta de `/fleet/result`
  ya rechaza el comando ajeno, y `ResponderConsentimiento` lo rechaza otra vez con su propio
  `AND device_id = ?`. La segunda es la que sobrevive si alguien reordena el handler.
- **Sólo se contesta una vez**, y esa condición está en el WHERE: sin eso un agente podría mandar
  «negada» y después «concedida», y la bitácora registraría la última — que es la que un atacante
  elegiría.
- **`entregarPantalla` está EXTRAÍDA y no duplicada**, porque ahora tiene dos llamadores. Copiarla
  dejaría dos lugares donde acuñar credenciales y dos donde recordar que el argv no puede llegar a
  la bitácora; la copia que se queda vieja es siempre la del camino que se usa menos, que acá es
  justo el de mayor autoridad.

**DOS ERRORES MÍOS, LOS DOS ATRAPADOS POR PRUEBAS:**

**Inserté la migración 40 ANTES de la 39.** `latestSchemaVersion()` devuelve la versión del ÚLTIMO
elemento del slice, no la mayor, así que pasó a decir 39 con la 40 ya escrita. Lo atrapó de rebote
la guarda de la plantilla de A45 —escrita hoy para otra cosa—, y eso fue suerte: **no había nada
que exigiera el orden**. Ahora sí: `TestLasMigracionesEstanEnOrdenAscendenteYSinHuecos`.

**`AbrirSesionPantalla` pisaba el estado** con `solicitada` siempre. Estaba bien mientras ése era
el único comienzo posible; A57 agregó el otro. Se abrió la lista a los DOS estados iniciales
legítimos, cerrada a propósito: sin esa restricción un llamador podría abrir una sesión
directamente en `activa` y la bitácora registraría un acceso que nunca pasó por la compuerta.

**Y un sabotaje declarado que no rompía nada**: quitar el `cerrada = nil` al conceder. No afecta el
flujo — pero sí el PANEL, que mostraría como terminada una pantalla que alguien está usando. La
prueba no lo cubría; ahora sí, y entonces el sabotaje sí falla.

**Y una tercera mentira, encontrada mirando el panel y no el código.** Una sesión en
`esperando_permiso` tiene `cerrada` vacío y tres minutos de ventana por delante, así que pasaba
las dos condiciones de `SesionViva.Abierta` — el panel de sesiones vivas habría dicho **«alguien
está mirando esta pantalla» cuando todavía nadie dio permiso y no hay contraseña acuñada**. Es
peor que un falso negativo: manda a alguien a interrumpir una sesión que no existe, o le enseña
que la columna miente. `sin_permiso` no necesita excepción porque cae por `cerrada`; éste es el
único estado que sí, y por eso se nombra en vez de barrer con una lista.

**Nueve sabotajes ejecutados** en esta parte.


**2026-08-29 (6) · A57, la mitad del `avisa`: el agente aprende a hablarle a la persona.**

El eje de consentimiento estaba completo del lado del cerebro —la política se fija, se guarda, se
resuelve por la más restrictiva, se aplica— y **vacío del otro**: nadie en la máquina destino sabía
dibujar nada. Mientras tanto `puede_preguntar` era 0 para toda la flota, así que un `pide` se
endurecía a `prohibido`, y un `avisa` abría la sesión dejando un WARN que decía que el aviso no se
pudo entregar. Las dos cosas honestas, ninguna suficiente.

- **«Saber avisar» se MIDE, y se miden las DOS mitades**: que haya dónde dibujar Y con qué. Una
  sola no alcanza — un Linux con `DISPLAY` y sin `zenity` no puede avisarle a nadie, y un servidor
  con `zenity` y sin sesión gráfica tampoco.
- **El motivo viaja pegado al `false`.** Sin él, un `pide` endurecido a `prohibido` en toda la
  flota es un cero sin explicación, y las tres causas —no hay escritorio, falta un paquete, el
  agente corre como servicio— se arreglan distinto.
- **`puede_preguntar` es un PUNTERO en el cuerpo del latido**, y ésa es la decisión que evita
  romper una flota mezclada: un agente VIEJO no manda el campo, y con un bool pelado eso sería
  indistinguible de uno que midió y dijo que no. El nil se saltea; el `false` explícito sí escribe.
- **La trampa de Windows, atajada donde vive.** Desde Vista los servicios corren en la SESIÓN 0,
  aislada del escritorio: un `MessageBox` lanzado desde ahí **no falla y no lo ve nadie**, y el
  proceso espera un clic que nunca llega. Eso es un `pide` que parece funcionar, tarda 60 s y
  termina en «nadie contestó» cuando la verdad es que no había dónde preguntar. La detección mira
  la SESIÓN del proceso, no si el binario existe.
- **Y se resolvió con stdlib pura.** `golang.org/x/sys/windows` trae `ProcessIdToSessionId`
  envuelto — y usarla la promovería de indirecta a DIRECTA, o sea la **séptima** dependencia de un
  repo que tiene seis por decisión. Se usó `syscall.NewLazyDLL`, el mismo patrón que
  `colector_windows.go`. `go.mod` no se movió.
- **En zenity el exit 0 NO es «anduvo», es «dijo que sí»**, y en osascript el exit code no sirve
  para nada porque vale 0 para cualquier botón. Leer mal cualquiera de los dos concedería acceso
  cada vez que la ventana llega a abrirse; están escritos con su porqué al lado.
- **`notify-send` se declara como NO capaz.** Avisa pero no pregunta, y la capacidad que este eje
  mide es la de PREGUNTAR: media capacidad reportada como entera endurecería mal un `pide`.
- **El texto del aviso nombra a quien entra.** «Alguien está viendo tu pantalla» no le sirve a
  nadie: sin el nombre no hay a quién preguntarle, y el aviso se vuelve ruido que se cierra sin leer.
- **No se encola un aviso que la máquina no puede mostrar**: quedaría pendiente para siempre en su
  cola y ensuciaría la bitácora. Se deja la constancia en el log, como antes.

- **Un aviso que espera un clic no es un aviso, es una pregunta sin opciones.** `zenity --warning`
  BLOQUEA hasta que alguien aprieta OK: la primera versión dejaba al agente esperando los diez
  segundos del timeout en CADA aviso, y como atiende los comandos EN SERIE, esa máquina se quedaba
  sin atender nada más —ni exec, ni pantalla, ni shell—. El cerebro la vería latiendo y muda, que
  es el peor estado porque parece sano. Ahora el aviso prefiere `notify-send` (vuelve en el acto)
  y el zenity de respaldo lleva `--timeout`. Son dos preguntas distintas —«¿con qué aviso?» y
  «¿con qué pregunto?»— y la herramienta buena para una es mala para la otra.
- **Y la guarda del cuerpo del latido hizo su trabajo**: `TestElCuerpoNoLlevaIdentidadNunca` tiene
  lista BLANCA, así que las dos claves nuevas rompieron la suite hasta que se las declaró — con el
  examen que su propio mensaje exige. Ninguna dice QUIÉN ES la máquina: son lo que sabe de SÍ
  MISMA, como `version` y `direccion`, y la única fila que pueden tocar sigue siendo la del token.

**Nueve sabotajes ejecutados.** Uno de ellos no lo atrapa una prueba sino el COMPILADOR —hacer que
`sin_respuesta` sea un alias de `negada` produce dos `case` idénticos en un switch— y queda anotado
así en vez de atribuírselo a la suite.


**2026-08-29 (5) · A58 cerrado, y el bug que apareció al USARLO.**

La exposición Tier B estaba construida, probada y desplegada, y **no la usaba nadie**. Se cableó
contra la base de Altura en Supabase: `altura-db` enrolada como Tier B con `metrics` y nada más,
`.musubi/flota-exposicion.yaml` apuntando al endpoint, y la credencial en el entorno del cerebro
—sólo su NOMBRE viaja en el archivo—. El sondeo mide por exposición y devuelve CPU, memoria y disco.

**EL `montaje` NO ERA UNA SUTILEZA.** El endpoint expone dos sistemas de archivos:

    /       71,7 GiB   ← el sistema operativo del contenedor
    /data    7,8 GiB   ← el volumen de la base, que es el que se llena

Sin declarar `montaje: /data` se mira la raíz, y entonces **una base LLENA se ve como ~10 % de
disco usado**. No es una imprecisión: es una alarma que no suena nunca. Medido con el endpoint
real: `/` al 12,5 % contra `/data` al 5,0 %.

**Y AL MIRAR LA PRIMERA RESPUESTA APARECIÓ A39 OTRA VEZ, EN LA TERCERA SUPERFICIE.**

El sondeo devolvió `uptime_seg: 0`. El endpoint de Supabase **no expone `node_boot_time_seconds`**
—cero líneas, medido—, así que ese 0 significaba «no se midió» y se leía como «arrancó recién»:
plausible, falso, y manda a investigar un reinicio que no pasó. `num_cpu` igual.

A39 arregló `filaDeMetricas` y el exportador **y ató los dos con una prueba**. La fila del SONDEO
quedó afuera de esa guarda, y A52 —que sí probó esa fila— cubrió `mem_libre` y `num_procesos` pero
no estos dos. **Son TRES superficies, no dos**, y no lo encontró ninguna prueba: lo encontró usar
el sistema.

**Y la primera guarda que escribí para taparlo no servía.** REHACÍA el tramo final de `sondearUno`
en vez de llamarlo, así que verificaba su propia copia: los dos sabotajes declarados la dejaban en
VERDE, y el comentario que le puse afirmaba lo contrario. Se extrajo `completarFilaDeSondeo` para
que la prueba llame al MISMO código que corre en producción. Con la costura real, los cuatro
sabotajes disparan.

La segunda guarda ata la lista de campos: si alguien agrega uno a la fila del sondeo y no lo
clasifica, la suite se pone roja. Es lo que le faltó a A39 la primera vez.


**2026-08-29 (4) · FASE 4 — Musubi aprende a medir lo que un servicio HACE, no sólo si corre.**

`musubi_fleet_service_declare` existe —lo dice su propia descripción— para declarar «un Tier B que
no enumera solo, **un bot**, un puente». Y hasta hoy **un bot declarado se quedaba en
`desconocido` para siempre**: su salud «pasa a tener estado cuando la máquina lo reporte», y a un
bot que vive en una base gestionada en la nube no lo reporta ninguna máquina. La capacidad estaba
declarada y era inalcanzable — el mismo patrón que este track viene persiguiendo, esta vez en el
plano de control.

Y lo que un bot tiene para decir tampoco entraba en `SaludServicio`: no es «corriendo» ni
«fallado», es «atendí 47 consultas en el último minuto, 3 salieron mal, el p95 fue 820 ms».

- **`fleet.Rendimiento`** (`internal/fleet/rendimiento.go`): ventana, atendidas, fallidas,
  desglose por resultado y latencias. **Acá el CERO es un dato, y es el más importante** — al revés
  que en todo el resto del track. `atendidas: 0` significa «miré y no pasó nada», que es lo que
  distingue un bot callado de un colector muerto. La distinción vive un nivel más arriba:
  `Rendimiento == nil` es «no se midió». Por eso los conteos son `int` y las latencias punteros.
- **La ventana viaja con los números.** «47 atendidas» no significa nada sin saber en cuánto
  tiempo, y deducirla del intervalo del colector ata el gráfico a un número que vive en otra
  máquina — el mismo error que `scheduler_flota.go` documenta al negarse a colgar el empuje del
  intervalo de sondeo.
- **`POST /fleet/service-health`**, con el token del DISPOSITIVO. **No poda y no estampa señal de
  vida**, y las dos cosas son el motivo de que sea una puerta aparte: podar borraría los otros 53
  servicios de la máquina (un colector de un bot no está en condiciones de afirmar un inventario),
  y estampar vida haría que un host cuyo AGENTE murió pero cuyo colector vive figure sano — y el
  colector es lo que menos se cae, porque es un cron de un minuto.
- **No crea servicios, y no es prudencia sino un bug evitado.** El camino del latido crea con
  `declared = 0`, podable por ausencia; el siguiente latido del agente —que enumera systemd y
  contenedores— borraría el bot. El colector lo recrearía un minuto después y el servicio
  parpadearía en el panel para siempre. Un bot entra por `service_declare`, que lo hace inmune.
- **Un reporte imposible no pisa la última salud buena.** Acá NO vale la asimetría del latido
  —guardar el servicio con la salud vacía— porque el servicio ya existe: no hay nada que crear.
- **Las dos superficies coinciden**, con la misma clase de guarda que cerró A39 un nivel más
  arriba: la tool trae `rendimiento` y el exportador emite `_handled`, `_failed`,
  `_window_seconds` y `_latency_p95_ms`, y una prueba las ata. **El desglose NO se exporta**: sus
  claves las elige quien reporta, y una etiqueta cuyos valores decide un tercero es cardinalidad
  sin techo. Se mira en la tool y en el panel, donde una clave nueva cuesta una columna.
- **El panel lo dibuja**, y marca con ⚠ el servicio que corre y falla más de 1 de cada 5 — algo
  que `musubi_fleet_service_up` NO PUEDE VER: systemd ve el proceso vivo conteste bien o mal.
- **Tres reglas de alerta** con su runbook: `ServicioFallandoPorDentro`,
  `ColectorDeRendimientoMudo` (que mira la DESAPARICIÓN de la serie, no su cero) y `ServicioLento`.
  Las tres se apagan solas donde no aplican: un servicio de systemd no dispara ninguna nunca.
- **`deploy/colectores/reportar-bot.py`** reemplaza a `collect-bot.py`. Mismo SQL, mismo marcador,
  mismos números — si algo se rompe al migrar, que se rompa en el transporte y no en la medición.

**Veintiséis sabotajes ejecutados** (10 del dominio, 7 de la puerta, 5 del panel, 4 de la guarda
cruzada), incluido el que importa de verdad: quitarle el `AND device_id = ?` al UPDATE, que dejaría
a cualquier máquina de la flota reportando que el postgres de producción está caído.

**LO QUE FASE 4 NO CIERRA, Y HAY QUE DECIRLO:**

- **`collect-supabase.sh` NO es redundante todavía, al contrario de lo que decía el plan.** Al ir a
  mirar: `.musubi/flota-exposicion.yaml` **no existe** en producción y la base de Supabase **no
  está enrolada** — o sea que **el parseo de exposición Tier B está construido, probado, desplegado
  y sin usar**. Ese colector es hoy el ÚNICO que mira esa base, y apagarlo la dejaría ciega.
  Registrado como **A58**.
- **`collect-infra.sh` sí es redundante campo por campo** —mide exactamente lo que el agente de
  Musubi mide, y nada que Musubi no tenga— pero empuja a OpenObserve, que alimenta la sección
  Monitoreo del CRM. Apagarlo es una decisión de **A33** —que desde el 2026-08-29 es **B20**—, no una limpieza.


**2026-08-29 · A56 — el panel ya tiene su concesión, y la ficha se había quedado abierta.**
Gio la agregó el mismo día y el panel pasó a mostrar vitales y servicios; la fila quedó en la
tabla por olvido. **Verificado en producción el 2026-08-29**: `panel-central` tiene
`fleet: {metrics: ["*"]}` y NADA más — ni `exec`, ni `screen`, ni `shell` —, igual que
`prometheus`. Un panel mira; una credencial que vive en la configuración de otro servicio es
exactamente la que no querés que pueda ejecutar nada.

**2026-08-29 (3) · A45 y A53 — `go test -race ./...` termina, y la suite de todos los días corre
3× más rápido de paso.**

A45 no era un deadlock ni una carrera: la corrida instrumentada nunca reportó un solo `DATA RACE`.
Era que `modernc.org/sqlite` —el SQLite en Go puro que evita cgo— corre ~10× más lento bajo el
detector, y **cada prueba abría una base nueva y aplicaba las 39 migraciones de cero**. Son 280
pruebas en `internal/mcp` y 82 en `internal/memory`.

**Medido antes de tocar nada**, que es lo que decidió el arreglo:

| | sin `-race` | con `-race` |
|---|---|---|
| una prueba con base | 0,79 s | **7,8 s** |
| quince pruebas de `internal/mcp` | — | **69,8 s → 12,9 s** |

Y el resultado, medido igual:

| | antes | ahora |
|---|---|---|
| `internal/memory` sin `-race` | 135 s | **34,6 s** |
| `internal/mcp` sin `-race` | 170 s | **39 s** |
| **`-race ./...` completo** | **nunca terminó en 30 min** | **8 min 12 s, todo verde** |

- **El arreglo es una plantilla que se copia.** Las migraciones son deterministas: se pagan UNA
  VEZ por binario de prueba y después se copia el archivo. La prueba lo siembra ANTES de llamar a
  `NewDbEngine`, cuyo `runMigrations` lee `user_version` = la última y no hace nada.
- **No agrega una sola rama a `NewDbEngine`**, y ésa es la propiedad que importa: una optimización
  de pruebas que metiera una rama en producción compraría velocidad con el riesgo de que el camino
  que corre en la CI no sea el que corre en el servidor. Acá el código es el MISMO en los dos lados.
- **Vive en `internal/memory` y no en `memtest`** porque las pruebas de `internal/memory` son del
  paquete `memory` y no pueden importar `memtest` sin cerrar un ciclo. `memtest` es un envoltorio
  fino con `*testing.T` para los paquetes de afuera; la alternativa era duplicar treinta líneas en
  dos lados, que es exactamente cómo una de las dos copias se queda vieja.
- **`TestLaBaseSembradaEsIdenticaALaMigradaDeCero`** compara el DDL objeto por objeto contra una
  base migrada de cero. Es la garantía de que el arreglo no cambia lo que las pruebas prueban: una
  suite que corre rápido sobre un esquema distinto del de producción es peor que una lenta.

Y el desglose de la corrida verde bajo `-race`: `cmd/musubi` 136 s · `internal/mcp` 379 s ·
`internal/memory` 454 s. La CI usa `-timeout 20m` POR PAQUETE, así que el más lento queda con
2,6× de margen.

**A53 · el plazo, no la carrera.** `TestPushDelPorteDeProduccionCruzaEntero` federa 14.000 nodos
(5,2 MB crudos, a propósito por encima de `maxRequestBody`) con plazos de 60 s; bajo el detector
comprimir y serializar eso pasa de 90 s. Se escala el PLAZO a 300 s cuando corre instrumentado,
con build tags en archivos `_test.go` para que la etiqueta no toque el binario de producción.
Achicar el grafo no era opción: su razón de ser es superar el tope de 4 MiB, así que tiene piso.
**Y el diagnóstico viejo estaba incompleto**: la ficha decía «falla aislado», y aislado el paquete
entero pasa en 288 s — lo que lo tumba es la CONTENCIÓN de la corrida completa, con todos los
paquetes instrumentados peleando por CPU. Mismo causante, mismo arreglo, pero el motivo anotado
mandaba a buscar donde no era.

**Un error mío que casi entra, y su prueba.** En el pase manual de los últimos ocho sitios convertí
`servidorSobre`, que **reabre el mismo directorio a propósito** para simular un reinicio del
cerebro. Sembrar ahí pisa la base con la plantilla vacía. Lo revertí, y después reapliqué el error
para confirmar que el peligro era real y no teórico: `TestElCooldownSobreviveUnReinicioDelCerebro`
falla con «el cerebro reiniciado actuó 0 veces: esperaba 1». La sustitución MASIVA era segura por
construcción —cada `t.TempDir()` devuelve un directorio nuevo—; el riesgo estaba sólo en el pase
a mano.

**Y un sabotaje declarado que no existía.** Puse un `wal_checkpoint` explícito diciendo que era
imprescindible; al ejecutar su sabotaje la suite quedó VERDE. Medido en vez de supuesto:

    abierto  →  memory.db = 4.096 bytes,  memory.db-wal = 910.552 bytes
    cerrado  →  memory.db = 434.176 bytes, el -wal ya no existe

`Close()` hace checkpoint solo al cerrar la última conexión. Se sacó la llamada en vez de dejarla
con un comentario que decía lo contrario, y los números medidos ocupan el lugar de la afirmación
falsa. Lo load-bearing no era el checkpoint sino **el ORDEN**, y eso sí tiene sabotaje real:
registrar la plantilla sin cerrar da un archivo de 4 KB con `user_version` en 0, y la prueba lo
dice con esas palabras.


**2026-08-29 (2) · A54 — el agente declara lo que va a tocar, y el despliegue lo verifica.**

Lo que quedaba abierto no era el arreglo de contenedores —ése ya estaba— sino que **nada ataba
una capacidad del agente a las rutas que necesita**. La próxima iba a repetir la forma exacta: la
función no anda, la unidad no dice por qué, y nadie sospecha del archivo que está bien.

- **La declaración** (`cmd/musubi/blindaje.go`): cada necesidad lleva ruta, modo de acceso, si es
  opcional, la directiva exacta de systemd que la concede, y —el campo por el que existe— **el
  SÍNTOMA**. A54 costó dos días porque el fallo no dijo «permiso denegado» en ningún lado: fue un
  `podman ps` con código 1. La ruta se deduce de un strace; el síntoma es lo que alguien tiene
  delante *dos días antes* de pensar en correr un strace.
- **Se declara lo que ESTA máquina va a hacer.** Sin podman ni docker instalados, esas rutas no
  son una necesidad — y es la MISMA señal que decide si el trabajo corre (`hayEnPath`, el criterio
  de `enumerarFuente`) la que decide si su blindaje importa, no dos listas que se desincronicen.
  Una necesidad de más manda a alguien a abrir un permiso que nadie usa.
- **El verificador** (`musubi agent --revisar-blindaje`): prueba cada ruta **tocándola de verdad**.
  No alcanza con `access(W_OK)` ni con mirar permisos — el confinamiento de systemd es un MONTAJE
  de sólo lectura y los bits del inodo siguen diciendo que se puede. El único chequeo que ve un
  `ReadWritePaths` faltante es crear un archivo y borrarlo, que es lo que `podman ps` hace y lo
  que fallaba. No pide token: un diagnóstico que exige credencial es inútil justo cuando hace falta.
- **TRES desenlaces y no dos.** «Falta» y «no se puede» tienen arreglos distintos —un `mkdir`
  contra una línea de systemd— y la primera versión los mezclaba: **reproduje el bug de A54
  mientras lo arreglaba**, con el verificador echándole la culpa al blindaje por una ruta que
  simplemente no existía. Un verificador así manda a alguien a editar una unidad que está bien.
- **Verificado contra la máquina real.** Corrido bajo `ProtectHome=read-only` en `musubi-server`,
  las tres rutas dieron `read-only file system` y el informe nombró **las tres líneas exactas que
  el drop-in ya tiene** — derivadas de forma independiente. Fuera del confinamiento sale todo en
  verde, y eso está dicho en la ayuda: correrlo desde un shell normal no prueba nada.
- **Casi repito el bug adentro del arreglo.** La primera versión resolvía el directorio de
  runtime leyendo `XDG_RUNTIME_DIR`. Medido contra el agente real: el proceso tiene `HOME` y
  `USER` y **NO tiene `XDG_RUNTIME_DIR`** — systemd sólo la exporta en unidades de USUARIO, y el
  agente es una unidad de sistema con `User=`. Podman lo sabe y cae a `/run/user/<uid>`, que es
  por qué encuentra sus locks igual y por qué el drop-in tuvo que conceder esas rutas. Leyendo
  sólo la variable, el verificador declaraba **nada** para `/run` en la única máquina donde
  importa: salía en verde sin mirar las tres rutas que rompieron A42. Ahora busca donde busca
  podman, y tiene su prueba y su sabotaje.
- **La guarda estructural**: `TestElBlindajeDeLaUnidadConcedeLoQueElAgenteDECLARA` compara la
  declaración contra la unidad y sus drop-ins. **De acá en más, una capacidad nueva sin su ruta
  rompe la SUITE, no la producción.** Y la guarda corre en las dos direcciones: una ruta que la
  unidad concede y el agente no pide también falla, porque un permiso que sobrevive a la
  capacidad que lo justificaba es un agujero que nadie va a cerrar — nadie se acuerda de para qué
  estaba.
- **Y no da consejo donde no aplica.** Fuera de Linux el verificador se calla y sale con 0:
  `ReadWritePaths` es una directiva de systemd, y en un Windows —donde corren dos de las tres
  máquinas de esta flota— habría emitido `ReadWritePaths=C:\Users\gio\...`, un consejo con
  forma de respuesta que no aplica a nada. Dar una instrucción equivocada con confianza es el
  modo de falla que A54 documenta; hacerlo adentro del arreglo sería el colmo.
- **La unidad base entró al repo.** `deploy/systemd/musubi-agente.service` sólo existía en el
  servidor: el blindaje del que el agente depende no estaba versionado, así que la guarda no tenía
  contra qué comparar. Se trajo del servidor (esa dirección es la segura) tras revisar que no
  lleva un solo secreto — la unidad nombra la RUTA del archivo del token, nunca su valor.
- **La frase que era mentira, corregida donde vive.** La unidad decía «El agente sólo LEE /proc
  y habla con loopback. Nada de esto le hace falta.» Fue cierta hasta A42 y después no, sin que
  nadie volviera a leerla — y es parte de por qué la unidad nunca fue sospechosa: describía con
  seguridad un agente que ya no existía. La copia del repo ahora cuenta lo que pasó y remite al
  verificador. **La unidad instalada conserva el texto viejo**: el drop-in ya cubre lo funcional
  y editar una unidad viva por un comentario no vale el riesgo — queda como cambio cosmético para
  el próximo despliegue del agente.
- Y el error de enumeración ahora nombra al sospechoso: un `podman ps` que falla manda a
  `musubi agent --revisar-blindaje` en vez de dejar el mensaje que costó dos días.

**Doce sabotajes ejecutados.** Uno no rompió nada la primera vez y **no fue debilidad de la
prueba sino mía**: gofmt había alineado la clave del struct y mi reemplazo no coincidió, así que
el sabotaje nunca llegó a aplicarse. Aplicado bien, falla.


**2026-08-29 · A38, A39, A49, A50, A51 y A52 — seis cabos de la misma familia.**
Todos eran lo mismo: código en producción cuyo modo de falla NO se veía desde
ninguna prueba, y en dos de los tres casos tampoco desde el log.

- **A50 · el empuje se quedaba mudo de tres maneras y sólo decía una.** El arranque exige la
  concesión `metrics` y se niega a arrancar sin ella, pero `principals.yaml` se recarga en
  caliente cada 10 s: la concesión se puede ir DESPUÉS de un arranque válido. Ahora
  `empujarUnaVez` la vuelve a mirar en cada tick y avisa —una vez, rearmándose al recuperarse—
  distinguiendo los tres modos: el principal borrado, el principal sin sección `fleet:`, y la
  concesión que apunta a proyectos sin máquinas. **Ninguno cuenta un fallo, y eso es la decisión**:
  `musubi_push_failures_total` significa «no llegó a destino» y en dos de los tres ni se intentó;
  ensuciarlo rompería `MusubiPushOTLPNuncaLlego`, que separa «se cayó» de «nunca anduvo».
  De paso apareció algo peor y más viejo: **`musubi_push_datapoints` no podía valer 0 nunca**.
  Su propio HELP dice «un 0 sostenido = el empujador corre y no exporta nada», y todos los
  caminos de salida temprana se salteaban el `Store` — el gauge publicaba el último conteo bueno
  para siempre. Un tablero que lo mirara veía el empuje sano mientras estaba muerto.
  El runbook ahora tabula los tres modos con el `grep` que los distingue.
- **A38 · la columna de procesos, y la RAM libre, en el panel.** Los dos campos llegan a
  `musubi_fleet_metrics` y a Prometheus desde U1 y **el panel no los dibujaba** — el mismo patrón
  que `agent_version`: dato guardado que ninguna interfaz muestra. Entran al cajón de vitales.
  La RAM libre pasa por un `bytes()` nuevo: sin formatear se lee `1073741824` y nadie la mira. Y
  `bytes()` distingue las dos cosas que este track no deja confundir — **null se dibuja «sin
  dato»** (Windows y macOS no exponen MemFree, y «0 B libres» se lee como una máquina a punto de
  morir) **y el 0 MEDIDO se dibuja 0**, porque un disco lleno tiene cero disponibles de verdad y
  ése es justo el número por el que suena la alarma. Las dos mitades tienen su sabotaje.
- **A39 · el cero mentiroso era más grande que el cabo.** Estaba anotado como «un diff de tres
  líneas» sobre `num_cpu`. Al ir a hacerlo apareció que **`uptime_seg` tenía el mismo problema** y
  es peor: un `num_cpu: 0` se lee como imposible y alguien sospecha, pero un `uptime_seg: 0` se lee
  como «arrancó recién» —plausible— y manda a investigar un reinicio que no pasó. Y los pares de
  memoria y disco también salían crudos.
  **El exportador de Prometheus ya lo tenía bien** —las series se emiten con `> 0` o con
  `Total > 0` como condición— y la tool no. Dos superficies que leen la MISMA muestra y no
  coinciden en qué es «no medido» es peor que una sola equivocada: el gráfico muestra un hueco, la
  tabla muestra un 0, y no hay forma de saber cuál miente.
  **Los pares se compuertan por su TOTAL, no por su propio valor**, y ésa es la parte que
  `enteroONull` no puede hacer: `disco_libre: 0` en un disco LLENO es un cero MEDIDO y verdadero —
  el peor momento posible para convertirlo en «no sé», porque es exactamente el número por el que
  suena la alarma. Lo custodia un caso de prueba propio.
  Lo cierra `TestLaTablaYElExportadorCoincidenEnQueEsNoMedido`, que **ata las catorce series del
  exportador a sus catorce campos de la fila** y falla si una de las dos superficies cambia de
  opinión sin la otra. Una serie renombrada rompe la prueba en vez de dejar el par colgado.
  De paso, `enteroONull` pasó a ser genérica: los tres campos que la necesitan no comparten tipo
  (`int` y `uint64`), y dos funciones con el mismo cuerpo es exactamente cómo una de las dos se
  queda sin el arreglo la próxima vez.
- **A49 · nada miraba el sobre.** `receptorDePrueba` leía el cuerpo y contaba requests: ni el
  método, ni el path, ni un header. `ultimoCuerpo` estaba **definida y sin llamar**. Se le agregó
  la captura del sobre y dos pruebas: el POST de `application/json` al path configurado con el
  cuerpo OTLP bien formado, y el bearer viajando en el header y nunca en la URL.
- **A51 · `incluir_revocados` prometía en su propia descripción algo que no podía dar.** Los
  servicios de una máquina revocada no salían NUNCA: el kill-switch de la revocación tumbaba el
  device antes de mirar la concesión, y las filas —que la migración 36 y `RevocarServiciosDeDevice`
  conservan A PROPÓSITO para la auditoría— no tenían por dónde verse. **Se arregló el
  comportamiento, no la promesa**: una auditoría que nadie puede leer no es una auditoría, y
  «datos guardados que ninguna interfaz muestra» es el patrón que este track viene persiguiendo.
  El arreglo es `PuedeVerHistorialDeDevice`, que limpia el flag y **delega** en `PuedeSobreDevice`
  en vez de repetir la cadena: misma tenencia, misma concesión, mismo tier, y una regla nueva
  aplica sola en los dos lados. **No es «admin y listo»** — eso derivaría una capacidad de flota
  del rol, que es justo lo que C1 prohíbe. Y la revocación sigue siendo absoluta para todo lo que
  TOQUE la máquina: exec, pantalla y shell pasan por `PuedeSobreDevice` y ahí el kill-switch manda.
  La fila trae `device_revocado` aparte de `revocado`: son dos bajas distintas y confundirlas hace
  leer «esto se dejó de usar» donde lo que pasó es «esta máquina salió de la flota con todo adentro».
- **A52 · la fila del sondeo de Tier B.** El agujero no era una aserción que faltaba sino un
  **fixture que no llegaba a los campos**: `lecturaProcFalsa` tiene siete secciones de ocho y un
  meminfo sin `MemFree`, así que producía `MemLibre = nil` y `NumProcesos = 0` — borrar
  `fila["mem_libre"]` del código no cambiaba nada observable. Con `lecturaProcCompleta` los dos
  sabotajes del verificador disparan, más un tercero: cruzar `MemFree` con `MemAvailable`, que en
  una máquina real son 3,5 GB de diferencia y dos números igual de plausibles.

**Costura nueva en `logx`.** El aviso de A50 no cambia ningún contador a propósito, así que su
único efecto observable es la línea de log — y una prueba que mirara sólo la contabilidad interna
del «avisar una vez» quedaría en verde con la línea borrada. `logx.Capturar` existe para eso. El
logger pasó a vivir en un `atomic.Pointer`: el empuje y el barrido loguean desde sus propias
goroutines, y una variable pelada sería una carrera de manual justo en las pruebas que existen
para atrapar fallas silenciosas.

**Veintiún sabotajes ejecutados**, y dos de ellos **no rompieron nada la primera vez**. El de A50: la aserción buscaba
«concesión \`metrics\`», que también aparece en el mensaje del caso de al lado, así que la prueba
pasaba por el motivo equivocado. Se afiló a la frase que sólo dice ese caso. El de A51 —saltear
la tenencia al auditar— lo atrapaba la guarda del TIER y no la de tenencia: el caso de prueba
pasaba por la tool, donde el barrido por proyecto filtra al vecino ANTES de llegar a la compuerta.
Se agregó la aserción directa contra la función, con su control positivo al lado.


S1 registro · S2 agente + las dos puertas · S3 la compuerta de tres lados · S4 telemetría Linux ·
S4b export a Prometheus + autorreporte + `README.en.md` + 9 reglas de alerta ·
S4c **colectores de Windows y macOS** (compilan en 6 combinaciones OS/arch) ·
**S5 ejecución remota auditada** (one-shot, con bitácora permanente y salida que caduca) ·
**S7 Tier B por SSH** (sin guardar credenciales: se invoca al ssh del sistema) ·
**S8 Tier C y la sonda remota** (parseo de /proc compartido por las tres fuentes; el techo de iOS declarado) ·
**S9 panel de flota** (página aparte del bundle WebGL; el estado viaja siempre; `—` nunca es `0 %`) ·
**S6 pantalla sobre RustDesk self-hosted** (contraseña por sesión que Musubi NUNCA guarda, vencimiento
aplicado por el agente, relay como systemd atado al tailnet). **FASE 1 COMPLETA.**

**S10 alertas y políticas** — cierra CINCO cabos de una vez, porque los cinco eran la misma
pregunta: qué hace el sistema cuando nadie está mirando.
· **A11** la poda cuelga del latido propio de la flota, no del mantenimiento de la memoria
· **A19** sondeo automático — y con él el **umbral de «en línea» POR TIER**, sin el cual el sondeo
  no arreglaba nada: un Tier B sondeado cada 5 min seguía figurando caído el 97 % del tiempo
· **A12** allowlist de comandos, en la CREDENCIAL y no en el aparato, exhaustiva una vez presente
· **A10** políticas de auto-heal que **no tienen autoridad propia**: actúan con la de un principal,
  por la misma compuerta y a la misma bitácora, y se apagan solas si se lo revoca
· **A4** Alertmanager con dead-man's switch — el silencio deja de ser indistinguible de la sordera.
**FASE 2 COMPLETA.**

**S9b + S10b — la deuda de S10, atendida antes de abrir nada nuevo.**
· **A24** el cooldown de las políticas sobrevive un reinicio (migración 33). Vivía sólo en
  memoria, y reiniciar es lo primero que alguien hace justo cuando las políticas están disparando
· **A23** el auto-heal se VE: `politicas_activas` para todos, el detalle con `exec`, y sobre todo
  **`puede_actuar`** — una política inerte se veía idéntica a una que funciona
· **A21** se llega a `/flota` desde el panel del cerebro y se vuelve. **Sin tocar el bundle**: el
  motivo anotado acá («habría que tocar el bundle WebGL») era incorrecto — la CI compara los
  bytes de `dashboard.bundle.js`, no los de la cáscara `dashboard.html`
· **de yapa**, un hueco silencioso que destapó el e2e: un `principals_file` RELATIVO se resolvía
  contra el CWD del proceso, y un archivo ausente NO falla —cae a modo legacy—, así que un
  servicio con otro `WorkingDirectory` degradaba toda la identidad por-miembro a un solo bearer
  admin-federado sin decir nada. Ahora cuelga del workspace.

**S6b la procedencia del `rustdesk_id`** — cierra A13, y **por un camino distinto al anotado**:
verificar contra el relay no era viable ni habría servido. Lo que sí ataca el caso real es la
COLISIÓN —dos máquinas diciendo ser la misma pantalla—, que es a la vez la firma del ataque y el
caso benigno más frecuente (imágenes clonadas: RustDesk deriva su id de la máquina). La pantalla
**se niega** en vez de avisar, la colisión se mira globalmente **sin nombrar lo ajeno**, y el
cambio de id queda escrito con su valor anterior.

**S5c shell en Tier A + el puerto de un Tier B** — cierra A25. A un Tier A **no le entra nadie**
(NAT, sin puertos abiertos), así que el canal es un ENCUENTRO: el cerebro deja la sesión esperando
y avisa por la cola de comandos; el agente se conecta desde su lado y abre el pty con `script`.
La guarda que importa es **«¿esta sesión es de ESTA máquina?»**: por ese canal viajan las teclas,
contraseñas de sudo incluidas. Y de paso, un hueco que apareció al empezar: **`gio@nas:2222` era
inalcanzable** — ssh no entiende esa forma y el error mandaba a depurar el DNS de un host sano.

**S5b shell interactiva (Tier B)** — cierra A5. La decisión que sostiene el slice: **`shell` es
una CUARTA capacidad y no se implica nunca de `exec`**. S10 había partido `exec` en «poder
ejecutar» y «poder ejecutar cualquier cosa»; una shell interactiva es el tercer permiso y se lleva
puestos a los otros dos, así que gatearla con `exec` habría vuelto decoración la allowlist por
comando. Además: el **id de sesión NO es una credencial** (cada request re-autoriza entero, así
que revocar corta el prompt abierto), dos techos que aplica el cerebro (vida e inactividad),
**contrapresión** en el buffer —la única salida que ni tumba el cerebro ni garglea la terminal—,
y la bitácora registra QUE hubo acceso sin guardar QUÉ se tecleó. Tier B por `ssh -tt`, que pone
el pty del lado remoto y evita todo syscall de pty. Modo crudo con el `stty` del sistema.

**S6c la pantalla que no tenía motor** — tapa la sombra de A18, que era un hueco **ACTIVO** y no
una tarea futura. La matriz le concede `screen` a Tier C y hace bien —un móvil TIENE framebuffer—
pero `methods_pantalla` sólo habla RustDesk, así que un Android pasaba la autorización, pasaba «en
línea», **acuñaba la contraseña, la mostraba la única vez que se muestra**, y encolaba el comando
en una cola que en Tier C no drena nadie. Faltaba una segunda pregunta: «¿este tier sabe honrar
`screen`?» la contesta la matriz; «¿y Musubi tiene con qué?» no la contestaba nadie. Ahora sí
(`fleet.MotorDePantalla`), **se niega antes de acuñar**, y la capacidad inerte se ve en el
inventario y en el panel en vez de dibujarse igual que una viva.

**S7b la shell y el exec contra un `sshd` DE VERDAD** — cierra A28, y la razón anotada para no
hacerlo era **medio incorrecta**: es cierto que no hay `openssh-server` y que instalarlo es del
operador, pero se puede bajar el `.deb` sin `sudo`, extraerlo y correr un `sshd` **sin privilegios**
en loopback, que sólo acepta al usuario que lo corre. Y ahí estaba esperando el bug: un `--` de más
después del host llegaba a la shell remota como parte del comando (`bash: --: invalid option`), así
que **TODOS los exec de Tier B fallaban** — S7 nunca funcionó contra un servidor real. Ninguna
prueba lo vio porque todas usan un `ssh` de mentira **que nunca corre una shell**. La prueba nueva
corta los argumentos en el destino, los junta con espacios y los corre por una shell real: es lo
que hace el sshd. Verificado además `-tt`, el pty remoto, la host key estricta, el `-p` del puerto,
`SetEnv=LINES/COLUMNS` y el cierre sin huérfanas. Es la **tercera** razón anotada que envejeció mal
(van A21, A13 y A28): los motivos también caducan, y este archivo hay que releerlo, no sólo apendarlo.

**Auditoría del propio registro** — se aplicó al archivo la regla que el archivo manda aplicar a
los specs, y **no se cumplía**. Nueve ítems declarados «fuera de alcance» ya se habían hecho en
slices posteriores: el enlace del panel, la poda de salidas, el export a Prometheus, los colectores
de Windows y macOS, las métricas de Tier B, el autorreporte de versión y dirección, los build tags,
las tools MCP y la CLI. Un spec que dice «esto no está» sobre algo que SÍ está es peor que un
pendiente: quien lo lee decide con información falsa. Los nueve quedaron tachados con el slice que
los cerró; dos que nunca tuvieron número lo tienen (**B16** `exec` en Tier C); y cada cabo vivo
**nombra su número de registro**, que es lo que vuelve el barrido auto-verificable.

Y la regla pasó a ser una prueba, con tres sabotajes: un cabo nuevo sin registro la rompe, vaciar
las tablas de ABIERTO.md la rompe, y —el modo de fallo peligroso— que el barrido deje de encontrar
los specs y pase vacío EN VERDE también la rompe.

**Auditoría del DESPLIEGUE** — la del registro miró los specs; ésta miró la máquina, y encontró el
hueco más grande del track: **la cadena de alertas no existía**. El cerebro exponía `/metrics` y
nadie lo scrapeaba, así que todo lo construido en S4b y S10 para vigilar estaba inerte. Dos
lecciones quedan: que `deploy/` tenía la CONFIGURACIÓN de las alertas y ningún camino de despliegue
para ellas (el cerebro sí tenía instalador; sus alertas no), y que **un registro de cabos que sólo
cubre código deja pasar la mitad del sistema**. Se agregó `deploy/docker/` y dos guardas que
custodian lo que se rompe solo: que los TRES archivos que fijan el puerto de Prometheus coincidan
—si divergen, `up{job="prometheus"}` queda DOWN y falla el instrumento que mide el fallo— y que no
vuelvan al **9090, que es de Cockpit**: ahí el riesgo no es que no arranque, es que alguien vea una
UI y crea que Prometheus anda.

**Despliegue real (2026-08-27)** — el track dejó de ser código y pasó a correr. Cerebro
`0.108.0-flota` en `musubi-server` (Rocky 10), migración 28→35 ensayada antes contra una copia de
la base de producción, dos máquinas enroladas —una Linux, una Windows— y las 19 alertas evaluando
contra Telegram. **Cierra la mitad Windows de A3** y abre **A30** y **A31**, que sólo se ven
cuando el agente tiene que instalarse en una máquina ajena de verdad.

**2026-08-28 · el cerebro redesplegado y el empuje ANDANDO en producción:**

- **A43 — los servicios llegan a Prometheus, y hay quien avise cuando uno se cae.** Tres series
  por servicio, por los DOS caminos de salida (scrape y empuje), compartiendo la tabla y el juego
  de labels con las de máquina — dos copias discrepan el día que alguien agrega un campo, y eso
  se descubre semanas después cuando dos dashboards muestran cosas distintas. **La compuerta no
  se evalúa dos veces**: los servicios se buscan sólo para las máquinas que ya pasaron
  `PuedeSobreDevice`, porque un segundo recorrido es un segundo lugar donde olvidarla.
  Tres alertas nuevas, separadas por lo que hay que HACER y no por el síntoma: `ServicioCaido`
  —que se **inhibe** si la máquina entera está caída, o una caída se vuelve cincuenta mensajes—,
  `ServicioReiniciandose` (anda a los tumbos: `up` no lo puede mostrar porque en cada instante
  está arriba) y `ServicioSinNoticias` (no sabemos cómo está, y no saber no es estar bien).
  Verificado contra la base de producción: **144 series de servicio y 45 de máquina**, con las
  seis etiquetas estables y **sin el pid** — una etiqueta que rota deja una serie muerta por cada
  reinicio, que es la forma más común de matar un Prometheus y no da un solo error mientras pasa.

- **A42 — el agente enumera sus propios servicios.** systemd (una sola llamada a
  `systemctl show '*.service'`, no una por unit), contenedores de podman y docker, servicios de
  Windows por el SCM, y launchd en macOS. **Verificado en producción: 54 servicios, 36 units y
  18 contenedores, sin declarar uno solo a mano.** Se reporta lo que ALGUIEN DECIDIÓ que corra
  (habilitado) más lo que está roto: una unit deshabilitada e inactiva es ruido y hay cientos.
  El orden es determinista y prioriza lo fallado, porque el cerebro poda por ausencia y un
  recorte inestable daría de baja y de alta los mismos servicios cada latido.
  **Y el inventario NO viaja en cada latido**: viaja cuando cambió, más un piso de 5 minutos.
  Colgarlo de todos rompió una guarda que ya existía —«un latido sin muestra es de decenas de
  bytes»— mandando 7.180; con el intervalo más corto de la flota eso son 7 KB cada diez segundos
  por máquina. La guarda quedó MÁS estricta que antes: ahora también custodia que no se repita.
  **Un defecto que sólo se vio desplegando**: `podman` no estaba en el enum de clases, así que
  el cerebro les vaciaba la columna en silencio — 18 filas correctas indistinguibles de las que
  de verdad no saben quién las corre. Se agregó, con `launchd` y `kubernetes`, y una prueba que
  ata el enum a lo que los enumeradores emiten.

- **El redespliegue**, con el script versionado y su ensayo previo contra una copia de la base
  real: 35 → 37 en 3,6 s, las tres máquinas y sus `rustdesk_id` intactos, y las dos tools nuevas
  vivas (13 de flota en total).
- **El empuje OTLP corriendo**: `musubi_push_last_success_seconds 3`, `failures_total 0`,
  `datapoints 45`. Las series aterrizan con su etiqueta `project`.
- **Y el problema que encender el empuje CREÓ, medido y cerrado el mismo día.** El scrape y el
  empuje traían los dos la telemetría de flota con distinto `instance`: no se pisaban, así que
  no se veía como un error — se veía como que todo andaba. Pero **cada regla de flota matcheaba
  dos series y cada alerta salía duplicada**: 5 alertas se volvieron 10 avisos. Se resolvió con
  la tesis del módulo, no con un parche: el scrape descarta `musubi_fleet_*` y se queda con lo
  del cerebro (98 → 53 series), el empuje se queda con la flota (45). **Un solo productor por
  dato.** Y las dos mitades quedaron atadas por una prueba, porque el `drop` sólo es correcto
  mientras exista el empuje, y el empuje sólo es no-duplicación mientras exista el `drop`.

**2026-08-28 · lo que sólo se podía cerrar tocando producción:**

- **A40 — el empuje OTLP, probado contra un Prometheus de verdad.** Se encendió
  `--web.enable-otlp-receiver` en `musubi-server` (el POST pasó de 404 a 200, las 19 reglas
  siguieron cargadas) y se agregó `fleet_otlp_real_test.go`: una prueba **opt-in** que empuja un
  payload real y después **lo consulta de vuelta**. Aceptó 9 puntos y devolvió
  `musubi_fleet_device_up{device="prueba-real-…"} = 1` con su etiqueta `project`.
  **Y midió los dos sabotajes, que corrigieron lo que yo creía:** mandar `timeUnixNano` como
  número **no** rompe contra Prometheus (lo acepta; eso lo atajan las pruebas con receptor de
  mentira), y ponerle una `unit` a la serie **pasa las 24 pruebas de mentira en verde**,
  devuelve 200, y deja la serie renombrada e inencontrable. Ése es el único sabotaje que sólo
  ve un Prometheus real, y es el que justifica la prueba.
- **A46 — el empujador ya se vigila.** Tres reglas en `musubi-alerts.yml`, con su sección de
  runbook cada una, y **las tres se apagan solas cuando el empuje está apagado** — que es lo único
  que permite instalarlas SIEMPRE sin enseñarle a nadie a ignorar el canal: `failures_total` vale
  0 con el empuje off, y `last_success_seconds` **no existe** hasta el primer empuje aceptado.
  Se separan por ARREGLO, no por síntoma: `Fallando` (el destino rechaza), `Mudo` (anduvo y paró
  sin contar fallos — la firma de A50), y `NuncaLlegó` (hay fallos y ni un éxito: falta el flag o
  el path está mal). Las tres expresiones se validaron contra el Prometheus real, no sólo contra
  el parser.
- **A48 — `go test -race` dejó de estar rojo.** El contador de `lectorQueCuenta` lo escribía el
  `writeLoop` de net/http después de que `Do()` volvía. Pasó a `atomic.Int64` con un único
  camino de lectura. Verificado: 3 de 3 corridas con carrera antes, 3 de 3 limpias después.
  **No lo puso rojo el trabajo de unificación** — se reprodujo en un worktree limpio de HEAD,
  3 de 3. La CI venía roja y no se veía porque `go test ./...` sin `-race` pasa entero.

**2026-08-27 · el plano de pantalla, desplegado y arreglado:**

- **La ruta de RustDesk** (`cmd/musubi/rustdesk_ruta.go`). El agente buscaba `rustdesk` sólo en el
  PATH; Windows no lo pone ahí. Dos máquinas con RustDesk **instalado y corriendo** figuraban sin
  `rustdesk_id`, y eso se lee como «máquina sin pantalla configurada»: la ausencia de plano visual
  se veía **idéntica** con RustDesk presente o ausente. Ahora se busca donde lo deja cada
  instalador oficial, `MUSUBI_RUSTDESK_BIN` fuerza la ruta y **falla si apunta a nada**, y el
  agente avisa una vez por motivo distinguiendo «no está» de «está y no contesta». Verificado en
  producción: `gio` → `132570932`, `kernelos-pc` → `1740888405`.
- **El relay propio, corriendo** (`deploy/rustdesk/compose.yml` + `preparar.sh`). Podman rootless
  en `musubi-server`, atado al tailnet, los cuatro puertos verificados. Que los dos caminos de
  instalación no se vayan a la deriva lo custodia `despliegue_relay_test.go`.
  **Falta que los clientes lo usen: eso es A35, y es acción del operador a propósito.**


**2026-08-28 · el inventario era un trinquete: sólo sabía achicarse.**

Encontrado **verificando A43 en producción**, no por una prueba. Prometheus exportaba 36 series de
servicio de `musubi-server` y la máquina corre **54**: los 18 contenedores estaban en la base
**revocados y con la clase en blanco**, y el agente los venía reportando bien en cada latido desde
hacía horas. Dos defectos encadenados, ninguno con error en ningún lado:

- **El agente mandaba inventarios incompletos** (`cmd/musubi/servicios.go`,
  `servicios_linux.go`). Cualquier falla de una fuente era un `continue`, con este razonamiento
  escrito: «perder el inventario entero porque una fuente falló sería cambiar información parcial
  por ninguna». Es falso — **el cerebro poda por ausencia**, así que la lista no dice «encontré
  esto», dice «esto es lo que corre acá». Un `podman ps` que falla una vez no manda menos
  información: manda la afirmación de que esos 18 contenedores dejaron de existir. Ahora
  `enumerarFuente` separa los tres desenlaces —no está / está y falló / anduvo— y una fuente rota
  **aborta el inventario del latido**. No mandarlo no borra nada, y no es silencioso: los
  servicios se ponen `fresco: false` y salta `ServicioSinNoticias`.
- **El cerebro no deshacía la poda** (`internal/memory/servicios.go`). El UPDATE del reporte
  llevaba `AND revoked = 0` y el INSERT chocaba con el índice único y se descartaba: la fila
  revocada no volvía **nunca**, aunque la máquina la reportara para siempre. Podar por ausencia y
  no despodar por presencia es una asimetría, no una precaución. Ahora un reporte resucita lo que
  la poda se llevó (`declared = 0`) y **sólo eso**: lo que dio de alta una persona sigue volviendo
  por `fleet_service_declare`, que es alguien decidiéndolo. El comentario original —«que vuelva a
  aparecer tiene que ser una decisión»— era correcto; el error fue aplicárselo también a la mitad
  que nadie decidió.

Las cuatro pruebas nuevas tienen su sabotaje **ejecutado**, y el par del cerebro está escrito como
par a propósito: la forma más cómoda de hacer pasar la resurrección —sacar el WHERE y listo— la
caza la otra mitad.

**2026-08-28 (bis) · el blindaje del agente prohibía el trabajo que A42 le dio.**

La causa raíz de lo de arriba, encontrada porque el arreglo la dijo en voz alta al primer arranque:
`podman está instalado y no se pudo consultar: exit status 1`. El agente **nunca** pudo enumerar
contenedores en `musubi-server` — los 18 estaban en la base de una carga anterior, y el primer
inventario del agente los podó.

`musubi-agente.service` declara `ProtectHome=read-only` y `ProtectSystem=strict`, con este
comentario: «El agente sólo LEE /proc y habla con loopback. Nada de esto le hace falta». Era cierto
cuando se escribió. **A42 le dio un trabajo nuevo y nadie volvió a mirar el blindaje** — y
`podman ps` no es una lectura: medido con strace, abre `db.sql` y seis locks en modo escritura
bajo el home, más dos en `/run/user/1000`.

Se resuelve con un drop-in versionado (`deploy/systemd/musubi-agente-contenedores.conf`) que abre
**esas rutas y nada más**. Se evaluó el socket de la API de podman, que necesitaría una excepción
más chica en la unidad: se descartó porque **concede lo mismo o más** —crear un contenedor con un
bind-mount del host— así que cambiar de puerta compra código, no seguridad. Lo que la excepción
concede, dicho sin adorno: el agente puede **manejar** podman, no sólo listarlo. El techo sigue
siendo el usuario `musubi`, que ya era dueño del store; lo que se pierde es el confinamiento de
montaje que lo separaba de él.

**El cabo que queda vivo, y no es este drop-in:** cada capacidad nueva del agente puede chocar con
su propio blindaje, y el choque se ve como «la función no anda» y no como «la unidad la prohíbe».
Pasó una vez y va a volver a pasar. Registrado como **A54**.

**2026-08-28 (ter) · Tier B deja de querer decir «SSH»: el transporte de exposición.**

Primer trozo del paso 4 de la unificación. `Tier B` siempre dijo «sin binario en el device, por su
protocolo nativo», y hasta acá el único protocolo era SSH — lo que dejaba afuera una clase entera
de máquinas que Musubi tiene que poder mirar: **las que no dan shell y sí publican sus vitales**.
Una base gestionada en la nube es el caso exacto, y es la que `collect-supabase.sh` viene mirando
desde afuera del sistema.

- **El parseo** (`internal/fleet/exposicion.go`) lee el formato de exposición de Prometheus sin
  traer una dependencia: son ocho familias de métricas, y el parser oficial completo —con sus
  exemplars y sus histogramas nativos— sería pagar todo para usar una esquina. El fixture es un
  recorte **literal** del endpoint real, con la referencia del proyecto redactada. Eso importó: un
  fixture inventado habría traído `node_boot_time_seconds`, y su AUSENCIA es justamente el caso
  que más cuidado necesita.
- **El viaje** no sigue redirecciones (un 302 hacia otro host es un SSRF con nuestra credencial),
  acota el cuerpo con un byte de margen (leer justo el techo y parsear lo que entró daría una
  Muestra armada con texto truncado), y **nunca deja la credencial en un error** — el error de
  `net/http` lleva la URL entera adentro y esa URL puede traer un token.
- **La configuración** (`.musubi/flota-exposicion.yaml`) guarda el NOMBRE de la variable de
  entorno con la credencial, nunca la credencial. Y **rechaza** una URL con usuario y clave
  adentro: un secreto que ya entró a un archivo versionado no se puede des-filtrar.

**Dos hallazgos de ir a mirar, que ninguna prueba de escritorio da:**

1. **La compuerta del parser y `Muestra.Valida` se contradecían.** La compuerta pedía sólo
   `MemTotal`; la regla de los pares del dominio exige el total CON su usado. Un endpoint con el
   total y sin el disponible pasaba la compuerta y lo rechazaban después con «la muestra no es
   creíble» — cierto, y mandando a mirar el lugar equivocado. Dos guardas sobre lo mismo que no se
   enteran una de la otra terminan discutiendo en el mensaje de error.
2. **El endpoint real CACHEA su respuesta.** Medido: el contador de CPU no se mueve en 45 s. El
   porcentaje es una derivada, así que dos sondeos dentro de esa ventana no tienen contra qué
   restar y sale **null**. Correcto — y significa que el intervalo de sondeo tiene que superar el
   caché. El colector que esto reemplaza reportaba **0 %** en ese caso, o sea una base ociosa,
   dibujada con confianza.

Dieciséis sabotajes, todos ejecutados. Uno de ellos —el de la credencial en el error— **no falló
la primera vez** porque el parche no había matcheado; se rehízo y ahí sí cayó, filtrando el token
en el mensaje tal como se predecía.

**Lo que este trozo NO cierra, y por eso `collect-supabase.sh` sigue vivo:** el endpoint publica
además `pg_database_size_bytes` y las conexiones del pooler, que **no son vitales de host** y no
entran en `fleet.Muestra`. Una de las tres alertas que hoy existen mira las conexiones del pooler.
Registrado como **A55** — y cerrado el mismo día, más abajo, con una salida que no era ninguna de las dos que esta nota anticipaba.

**2026-08-28 (quater) · A55 cerrado, y NO como decía la nota: el plano de aplicación es de
Prometheus.**

A55 quedó anotado con dos salidas —extender el dominio, o modelar los números como salud de un
servicio— y al ir a hacerlo, las dos eran la equivocada. La tool de Musubi dice, y sostiene,
que **guarda el PRESENTE y que la serie temporal la guarda Prometheus**. Construir adentro de
Musubi un mecanismo para cargar gauges arbitrarias contradice ese límite escrito, y lo contradice
justo para reimplementar lo que Prometheus ya hace mejor.

Así que: **Musubi mide la máquina, Prometheus mide la aplicación**, sobre el mismo host y sin
pisarse. No es duplicación —son datos distintos— y la regla del track sigue en pie porque el
scrape nuevo TIRA todo `node_*`: de los vitales del host el productor es Musubi. Sin ese descarte
habría dos series de memoria para la misma máquina y las alertas saldrían dobles, exactamente
como pasó al encender el empuje OTLP.

- `deploy/prometheus/scrapes/altura-db.yml.ejemplo` — el scrape, cargado por un glob nuevo
  (`scrape_config_files`) con la misma lógica que las reglas: la referencia real del proyecto no
  viaja en el repo. Verificado contra promtool 3.1.0, incluido el detalle de que el archivo de
  sitio necesita la clave `scrape_configs:` adentro y una lista pelada se rechaza.
- `deploy/musubi-alerts-altura.yml` — cuatro reglas, validadas contra el Prometheus real.

**El hallazgo: una de las tres alertas de producción no podía sonar.** El alerter tenía
`("pooler_conns", 350, "Conexiones del pooler (de 400)")` sobre
`sum(pgbouncer_pools_server_used_connections)`. Dos números tipeados a mano y de cosas distintas:
el 400 es `pgbouncer_config_max_client_connections` —el límite del lado **cliente**— y lo que
sumaba son las conexiones del lado **servidor**, que es otro pool y mucho más chico (medido:
`free_servers` 50, `used_servers` 0, las tres sumas en 0). Vigilaba un número que tendría que
multiplicarse por siete para tocar su umbral. **Nunca sonó, y «nunca sonó» se lee igual que
«todo bien».** La regla nueva divide por la métrica que el propio pooler publica: si Supabase
cambia el plan, se ajusta sola.

Veintitrés sabotajes en total en este trozo y el anterior. **Dos de las pruebas de este archivo
estaban mal escritas y el sabotaje las dejó en verde:** una tenía un lazo que hacía `return` al
encontrar justo lo que decía prohibir, y la otra buscaba la métrica del denominador en el TEXTO
ENTERO — y la encontraba en el comentario que explica el error. Las dos se reescribieron para
mirar la regla y no el archivo, y ahí sí cayeron.

**2026-08-28 (quinquies) · la auditoría de las 25 reglas: dos ciegas más, y el dato que ya estaba.**

Después de encontrar que la alerta del pooler no podía sonar, se auditaron **las 25 reglas cargadas
en el Prometheus real**, una por una: se extrajeron los nombres de métrica de cada expresión, se
consultó cuántas series tiene cada uno, y para las de flota se evaluó el LADO IZQUIERDO del umbral
contra los valores de hoy. No es una revisión de escritorio: es contra los datos que hay.

Salieron limpias 22 de 25. Las tres que no:

- **`ServicioReiniciandose` estaba ciega para 18 de 54 servicios.** 54 series de
  `musubi_fleet_service_up` y sólo 36 de `musubi_fleet_service_restarts_total`; los 18 que
  faltaban eran los contenedores. Un contenedor con `restart: always` en bucle de caída es EL
  caso para el que existe esa alerta. `podman ps` sí sabe decirlo (`{{.Restarts}}`) y el agente
  no lo pedía. **Arreglado** — con degradación de formato, porque `docker ps` no conoce ese campo
  y con la regla nueva («una fuente que está y falla aborta el inventario») pedirlo a secas
  convertiría «este docker no entiende un campo» en «esta máquina no reporta nada».
- **`PoliticaQueNoCura` y `PoliticaSinPermiso` no tienen series**, porque no hay ninguna política
  configurada. Verificado, no supuesto. Es el caso «una regla cuya precondición no se cumple» que
  este archivo ya discute; son `increase(...) > N`, así que no disparan en falso. Se dejan.

  > **ESTA EXPLICACIÓN ERA CIERTA Y TAPABA LA REAL (2026-08-31).** Se configuró la primera
  > política de verdad, disparó —`acciones=1` en el barrido, con su línea «política dispara» en
  > el journal— y la serie **seguía sin existir**. El `metric_relabel_configs` del job `musubi`
  > descartaba `musubi_fleet_.*` entero, y `musubi_fleet_policy_actions_total` es la ÚNICA de esa
  > familia que el empuje OTLP **no** lleva: sale sólo del scrape. Así que las dos alertas no
  > podían dispararse **nunca**, ni con políticas configuradas y actuando.
  >
  > Dos causas apiladas, y la de arriba alcanzaba para cerrar la pregunta. Sólo se vio porque se
  > hicieron las DOS mitades —configurar una política *y* verla disparar—; con una sola, la
  > conclusión hubiera sido «ahora sí anda» o «sigue sin haber políticas».
  >
  > Y el dato que más incomoda: el comentario del propio `prometheus.yml` documentaba la regla
  > correcta (`musubi_fleet_device_.*`) mientras el código decía otra cosa. La documentación
  > tenía razón hacía meses y nadie las comparó. **Arreglado**: el drop nombra las dos familias
  > empujadas (`device_` y `service_`), y `TestElScrapeYElEmpujeNoTraenLoMismo` ahora falla
  > también si alguien lo ensancha de vuelta — sabotaje ejecutado, no supuesto.

**Y el hallazgo que explica todo lo demás: `agent_version` se guardaba y no se mostraba.**

`kernelos-pc` figuraba **en línea, latiendo cada 30 s, con CERO servicios**. Eso tiene dos causas
opuestas —binario anterior a la enumeración, o enumerador roto— y no había forma de distinguirlas.
El dato para hacerlo estaba en la base desde el principio: el agente manda su versión en cada
latido y `LatirDevice` la escribe. Ninguna tool la mostraba. Una columna llena que no se podía
leer.

Al sacarla a la luz, la respuesta fue inmediata:

    gio            v0.106.0-28-gdf2ec21-rustdesk
    kernelos-pc    v0.106.0-28-gdf2ec21-rustdesk
    musubi-server  0.111.1-trinquete.a3053e3

Las dos Windows corren un binario de **tres commits antes de A42**. No tienen enumeración de
servicios: no está rota, no existe. **El inventario de servicios cubre hoy una de tres máquinas**,
y eso no se veía en ningún lado.

Se agregó `MaquinaSinInventario`: un Tier A que late y no dice qué corre adentro. Cubre las tres
causas del mismo síntoma —binario viejo, enumerador roto, y la fuente que abortó el inventario a
propósito— porque las tres piden lo mismo: que alguien mire. Validada contra los datos reales:
dispara para `kernelos-pc`, no para `musubi-server` (que sí reporta) ni para `gio` (que está
caída, y ésa la cubre `MaquinaCaida`).

**Sobre `gio`, que llevaba dos días anotada como «apagada»: la causa es de diseño y estaba escrita.**

Responde al ping por el tailnet con 145 ms: la máquina está encendida y el agente no está
corriendo. El porqué estaba en el propio instalador: `agente-windows.ps1` registra la tarea con
**`-AtLogOn`**. El agente vive mientras haya alguien logueado, así que un equipo que se reinició
de madrugada y quedó en la pantalla de bloqueo **figura caído estando vivo**.

La elección estaba justificada en un comentario del script («un servicio de Windows exige
elevacion y un envoltorio») — lo que faltaba era **la consecuencia**, y sin ella el síntoma se
leyó como «la máquina está apagada» durante dos días.

Ahora el instalador tiene `-AlArranque`: registra al arranque y como SYSTEM, sin depender de que
nadie inicie sesión. Es **opt-in y no el default a propósito**, porque correr el agente como
SYSTEM cambia lo que la flota puede hacer en esa máquina — `musubi_fleet_exec` pasaría a
ejecutarse con privilegios de SYSTEM. Eso es una decisión de seguridad y la toma el operador, no
el despliegue. El camino por defecto ahora **avisa en pantalla** qué pasa si la máquina se
reinicia, y una prueba custodia las dos mitades: que el default no escale, y que su costo esté
dicho.

**2026-08-28 (sexies) · la limpieza de la tabla, y el vigilante que nadie vigilaba.**

Al preguntar «qué falta», lo primero fue verificar la tabla en vez de recitarla. Tres entradas
estaban vencidas y se borran, con lo que se midió:

- **A29** «la cadena de alertas nunca se desplegó» → Alertmanager 0.28.0, 23 h de uptime, dos
  receptores (`default`, `watchdog`), tres alertas en vuelo. Desplegada.
- **A34** «el servidor corre un binario 8 commits atrás» y **A47** «el redespliegue es una puerta
  de una sola dirección» → el cerebro corre `0.111.1`. Cruzada, y con vuelta atrás que también
  deshacía el esquema.

Y **A35 sigue viva y confirmada**: el relay arranca (`Start`, `relay-servers=…`) y su log no
registra un solo cliente. (El `Failed to store config: Bad configuration directory` que aparece
dos veces al arrancar **es ruido**: la clave `id_ed25519` está en el volumen desde el 27 y
sobrevivió al reinicio del 28. Se verificó antes de asustarse.)

**Lo que apareció mirando: el dead-man's switch no estaba «sin armar», estaba FALLANDO.**

`MusubiSiempreViva` sale cada 5 minutos hacia el receptor `watchdog`, y ese receptor apunta a
`url_file: /etc/musubi/watchdog_url` — un archivo que **no existe**. Medido:

    alertmanager_notifications_failed_total{integration="webhook"}  279
    alertmanager_notifications_total{integration="webhook"}         310
    alertmanager_notifications_total{integration="telegram"}         31   (0 fallos)

**387 errores desde el 2026-08-27 13:54**, o sea 32 horas, cada 5 minutos, mientras el MISMO
Alertmanager entregaba por Telegram sin un solo fallo. Un canal roto al lado de uno sano.

Y nada lo contaba: Prometheus scrapeaba **dos** targets —el cerebro y a sí mismo— y Alertmanager
no era ninguno. El error vivía en el log de un contenedor, que es donde las cosas van a no ser
vistas. Se agrega el job y la regla `CadenaDeAlertasFallando`, agrupada por `integration` y no por
`reason` para que un canal que rota entre motivos no dé varias alertas de lo mismo.

**Lo que esa regla NO puede hacer, dicho:** si la cadena entera muere, la alerta que avisa de eso
tampoco sale. Eso no lo arregla ningún scrape — lo arregla el dead-man's switch externo, que es
justamente lo que estaba roto. La regla cubre el caso real y frecuente: un receptor caído mientras
otro anda. Crear `watchdog_url` sigue siendo **acción del operador** (A22), y ahora el runbook
tiene los tres comandos exactos.

**2026-08-28 (septies) · el visualizador existía y estaba tapiado. El síntoma culpaba al cerebro.**

Gio dijo, con razón, que del módulo de monitoreo no había visto nada. Al ir a mirar por la puerta
por la que él mira —y no por la de atrás, que es la que yo venía usando— el panel de flota
contestaba esto:

    {"estado":"caido","detalle":"no se pudo determinar de qué proyecto listar la flota"}

**La página `/flota` estaba construida desde S9** —tabla de máquinas, sección de servicios,
botones de pantalla y exec— y su API no podía traer un solo dato.

La causa: el principal del panel es `panel-central`, `read: all` con `project_id: ""` **vacío a
propósito**, porque no pertenece a ningún tenant. Y `fleetReadScopeFor` cae al `ProjectID` del
principal cuando no se declara un proyecto. Vacío → error. **Las tres tools de lectura fallaban
igual**: `fleet_list`, `fleet_metrics` y `fleet_services`.

Y el síntoma MENTÍA, que es lo peor de todo: el panel dibujaba `estado: caido`, que se lee como
«el cerebro se murió», con el cerebro latiendo y exportando 233 series. Un panel que culpa al
backend por su propio problema de alcance manda a depurar el lugar equivocado.

**La salida no fue aflojar el WHERE por proyecto** —eso sería un «listar todo» y se llevaría
puesto el aislamiento entre tenants—: es enumerar los proyectos y consultar cada uno POR SEPARADO,
que es lo que el export federado a Prometheus ya hacía desde S11. **La maquinaria estaba
(`ProyectosConDevices`); las tools no la usaban.** Y cada fila ahora dice de qué proyecto es: con
`read: all` la tabla mezcla clientes, y una fila que no lo dice invita a actuar sobre la máquina
de otro.

Cuidado especial en `fleet_services`: filtrar por nombre de máquina no puede volverse un oráculo
de qué máquinas existen en el proyecto ajeno. Con el lazo, «no está en este proyecto» se saltea en
silencio y la forma de la respuesta no cambia.

**Verificado contra la base real**, con un cerebro y un panel temporales sobre una copia:

    estado: vivo
    gio            cpu=2.41%  disco=70.3%  servicios=None
    kernelos-pc    cpu=6.53%  disco=85.3%  servicios=None
    musubi-server  cpu=3.52%  disco=49.5%  servicios=54

**Queda una mitad que es del operador, y es config, no código:** `panel-central` no tiene sección
`fleet:` en `principals.yaml` —el principal `prometheus`, justo debajo, sí la tiene—, así que ve
QUÉ máquinas hay y no CÓMO están: `sin_permiso: 3` en métricas y `sin_permiso: 54` en servicios.
Es la compuerta funcionando como fue diseñada; nadie se la concedió. Alcanza con
`fleet: {metrics: ["*"]}` y nada más — un panel mira. Registrado como **A56**.

**La lección de método, que es la que importa:** durante días se reportó un sistema sano mirando
las tools, Prometheus y las series, y **nunca se abrió la pantalla por la que mira el operador**.
Todo lo que se verificó era cierto y ninguna de esas verificaciones tocaba el camino que él usa.

**2026-08-28 (octies) · fase 1 de la maqueta: el modelo de autoridad empieza por el dominio.**

Después de investigar seis proyectos de referencia (MeshCentral, Teleport, Guacamole, Fleet/osquery,
Netdata/Zabbix, Tactical RMM) y escribir la maqueta de tres planos, arranca la fase 1 por el
dominio, que es lo que no se puede agregar después.

**`screen` partido en dos.** Era un solo bit, así que dárselo a alguien para que DIAGNOSTICARA le
daba también el teclado y el mouse; la alternativa era no dárselo, y entonces no podía ayudar.
Ahora hay `screen:view` y `screen`, con una implicación **asimétrica**: quien controla puede mirar
—negárselo sería un absurdo—, quien mira no puede controlar —si pudiera, la capacidad nueva sería
decoración—. Copiado de MeshCentral (`MESHRIGHT_REMOTECONTROL` contra `MESHRIGHT_REMOTEVIEWONLY`).

**Compatibilidad hacia atrás, que no es un detalle:** `screen` sigue significando exactamente lo
que significaba. Redefinirlo como «sólo mirar» habría sacado el control a todos los que hoy lo
tienen, en silencio, hasta que alguien lo necesitara.

**El eje de consentimiento.** Es la ausencia más grave que tenía el modelo: una sesión de pantalla
se abría y la persona sentada enfrente no se enteraba. Cuatro grados ORDENADOS —`libre` < `avisa`
< `pide` < `prohibido`— y de ese orden sale la única regla que importa: **cuando dos fuentes
discrepan, gana la más restrictiva**. No es una cascada donde lo específico pisa a lo general: con
cascada, un `libre` en la fila de UN dispositivo anularía un `pide` puesto en el proyecto entero, y
el agujero se abriría por el lado que menos se audita.

El default es `avisa`, y las dos alternativas fallan por motivos opuestos, los dos escritos en el
código: `libre` deja cada máquina nueva sin protección sin que nadie lo haya decidido; `pide` traba
sesiones por algo que nadie configuró, y eso enseña a poner `libre` en todos lados para que deje de
molestar — un default demasiado estricto termina en menos seguridad.

**Una prueba encontró un bug propio antes de que existiera:** `ResolverConsentimiento` arrancaba el
acumulador en el default y tomaba el máximo, con lo cual `avisa` quedaba de PISO y **`libre` era
inalcanzable** aun declarándolo en todas las fuentes — contradiciendo el comentario que la propia
función tenía escrito arriba. Quedó con prueba propia porque la forma de romperlo (un acumulador
que arranca en el default) es demasiado natural para no volver.

Seis sabotajes en este trozo, todos ejecutados. **Lo que falta de la fase 1:** el eje existe y está
probado, y **todavía no está enchufado** — falta dónde se guarda por máquina y que el agente sepa
preguntar. Eso, más la sesión como objeto del dominio, es lo que sigue.

**2026-08-28 (nonies) · el consentimiento deja de ser un tipo suelto y se aplica.**

La migración **38** agrega DOS columnas a `devices` y no una, porque son hechos de dueños
distintos: `consentimiento` es una POLÍTICA que escribe quien administra y no cambia sola;
`puede_preguntar` es una CAPACIDAD MEDIDA que reporta el agente y cambia con el mundo. Juntarlas
obligaría a que la política mienta sobre el hardware, o a que un latido pise la política.

`consentimiento` arranca VACÍO y no en un grado: el default vive en el dominio, y tenerlo también
en el esquema dejaría las filas viejas atrás el día que cambie. `puede_preguntar` arranca en 0
para todos, y eso es correcto aunque incomode — ningún agente desplegado sabe preguntar todavía, y
arrancar en 1 sería afirmar una capacidad que nadie midió.

**`musubi_fleet_consent`**, la tool que faltaba: una columna que nadie puede escribir es
decoración. Es **admin y no `screen`** a propósito — si quien tiene acceso pudiera aflojar la
política, se estaría autorizando a sí mismo a no avisar y el eje sería adorno.

**El camino de pantalla lo consulta antes de acuñar nada**, en el mismo lugar donde se verifica el
motor y por el mismo motivo: el daño de mirarlo tarde no es fallar, es ENTREGAR una contraseña de
sesión —que se muestra una sola vez— para una sesión que no se tenía que abrir. Va después de la
compuerta de capacidad: quien no tiene `screen` no puede enterarse de la política de una máquina
que no debería saber que existe.

**Tres decisiones que quedan escritas:**

1. **`pide` sin interlocutor se endurece a `prohibido`, no se afloja a `libre`.** La salida cómoda
   convierte la configuración más estricta en la más permisiva justo en las máquinas donde nadie
   está mirando. El costo es real: `pide` en un servidor headless traba el acceso. Es un error de
   configuración VISIBLE, que es la clase buena.
2. **La degradación se dice al configurar**, no cuando alguien no puede entrar: la tool devuelve
   `guardado` y `efectivo` con la nota de por qué difieren.
3. **`avisa` no bloquea y deja constancia de que el aviso no se entregó.** Bloquear cerraría la
   flota por una capacidad que nadie desplegó; prometerlo en silencio sería justo lo que este eje
   viene a evitar.

Cuatro sabotajes más (48 en la tanda). **Lo que falta:** la mitad del agente —dibujar el diálogo y
reportar `puede_preguntar`—. Hasta entonces `pide` es honesto: bloquea, en vez de fingir.
Registrado como **A57**.

**2026-08-28 (decies) · la sesión única resultó ser una VISTA, no una tabla. La maqueta decía otra
cosa y estaba equivocada.**

La maqueta de tres planos proponía fusionar `screen_sessions` y `shell_sessions` en una sola tabla:
tienen casi las mismas columnas y eso invita. **Al ir a hacerlo, la encuesta del código dijo que
no.** Las TABLAS se parecen; los COMPORTAMIENTOS no:

    shell     UltimoTrafico (techo de inactividad) · una sola abierta por (principal × máquina)
              · un barrendero que cierra las vencidas
    pantalla  ninguna de las tres

Una tabla común tendría columnas que sólo aplican a la mitad de sus filas — el olor de esquema que
este repo evita en todos lados, y el mismo error que sería meter `UltimoTrafico` en la vista y
dejar que su cero se lea como «sin tráfico» en vez de «no aplica».

Lo que sí se comparte es la FORMA DE AUDITORÍA —quién, dónde, cuándo, cómo terminó— y eso es una
vista. La consola necesita listar; no necesita que sean la misma fila. Queda escrito en el código
por qué la maqueta decía otra cosa, y bajo qué condición valdría revisarlo: el día que aparezca una
tercera modalidad que se comporte como una de las dos.

- **`fleet.SesionViva`** — la forma común, con la modalidad viajando (una lista que junta pantallas
  y shells sin distinguirlas no sirve para decidir nada) y SIN los campos propios de cada una.
  `Abierta` se DERIVA: una columna de estado miente en cuanto nadie la actualiza, y acá mentiría
  diciendo que alguien sigue adentro de una máquina cuando ya salió. Las tres formas de estar
  cerrada están cubiertas, incluida la que se olvida — una sesión **sin vencimiento no es eterna,
  es una fila mal formada**.
- **`SesionesVivas`** — lee las dos tablas y las junta. El tope se aplica POR MODALIDAD y después
  al total: sin eso, un proyecto con miles de shells devolvería sus tres pantallas fuera del corte
  y se leería como «acá no hay sesiones de pantalla», que es distinto de «hay, y no entraron». Los
  nombres se piden CON las máquinas revocadas: una sesión sobre una máquina dada de baja sigue
  siendo un hecho de la auditoría, y perder su nombre justo ahí es perderlo cuando más se necesita.
  El orden desempata por id porque dos sesiones creadas en el mismo instante —abrir pantalla y
  shell juntas desde un panel— saldrían distinto en cada llamada.

Seis sabotajes más (**54 en la tanda**). Y una prueba volvió a corregir a su autor: fijaba los ids
a mano cuando los acuña el storage, así que fallaba por eso y no por lo que decía custodiar.

**Lo que falta:** exponer la vista en `musubi_fleet_sessions`, que hoy sólo lista pantallas.

**2026-08-29 · la vista llega a la tool, y partir una capacidad tenía una mitad olvidada.**

`musubi_fleet_sessions` deja de listar sólo pantallas y trae las dos modalidades. Con eso
aparecieron dos cosas, y las dos las encontraron pruebas.

**El bug: partir `screen` exigía tocar DOS ejes y sólo se tocó uno.** La implicación quedó puesta
en el de la credencial (`tieneGrant`) y NO en el del aparato (`Device.Permite`), que comparaba por
igualdad. Una máquina enrolada con `caps: ["screen"]` —o sea TODAS las existentes— no tiene
`screen:view` en su lista, así que figuraba incapaz de mirar la pantalla que ya deja controlar.
El efecto habría sido **silencioso y retroactivo**: la bitácora de sesiones vacía para toda la
flota, sin un solo error. Lo cazó una prueba que ya existía.

**La compuerta de la bitácora es POR MODALIDAD.** Antes la tool listaba sólo pantallas, así que
`screen` alcanzaba para todo lo que devolvía; ahora también trae shells, y usar la misma capacidad
para las dos dejaría ver **quién tuvo un prompt** a alguien que no puede abrir uno. Las pantallas
piden `screen:view` —quien ya puede mirar esa pantalla no gana nada con que le oculten quién más
la vio— y las shells piden `shell`.

**Y una invariante declarada sin prueba es decoración:** el sabotaje de generalizar esa compuerta
NO falló nada la primera vez. El cambio más sensible de la tool no tenía guarda. Se escribió, y
ahora la fuga que el comentario describía tiene quien la cace.

`abierta` viaja DERIVADO y no el estado guardado: una sesión puede figurar `activa` habiendo
vencido sin que nadie la marcara, y dibujar el estado crudo mostraría gente adentro de máquinas de
las que ya salió.

Y `puedo` ahora lista las capacidades IMPLICADAS, que es lo correcto: `puedo` no dice qué te
concedieron —eso es `caps`— dice qué podés EJERCER ahora. Un panel que decide qué botones habilitar
tiene dos, no uno. El orden va de menos a más poder.

**58 sabotajes en la tanda.** Con esto la fase 1 queda sustancialmente cerrada del lado del
cerebro; lo que falta es A57, la mitad del agente.

**2026-08-29 (bis) · verificado en producción, y otro dato guardado que nadie podía leer.**

El despliegue de la fase 1 entró y se verificó contra la flota real. **La implicación funciona
sobre datos existentes**: `gio` y `kernelos-pc` están enroladas sólo con `screen` —ninguna declara
`screen:view`— y su `puedo` ahora lista las dos. Ése era el bug retroactivo que habría vaciado la
bitácora de sesiones de toda la flota.

Y la compuerta admin del consentimiento se verificó del modo correcto: el token del asistente es
`writer`, así que la tool lo rechazó.

**El hueco que apareció al verificar:** `musubi_fleet_consent` escribía la política y NINGUNA tool
la mostraba. Una política de acceso que no se puede leer no se puede auditar — el mismo hueco
exacto que tenía `agent_version`, encontrado del mismo modo: usando la cosa, no escribiéndola.

Ahora el inventario trae **los dos valores y no uno**: `consentimiento_efectivo` (lo que RIGE) y
`consentimiento` sólo si alguien lo DECLARÓ. Su ausencia dice algo distinto de su presencia —
«nadie lo decidió, rige el default» no es «alguien puso avisa»— y ésa es la pregunta que un auditor
hace primero. Más `puede_preguntar`, que es lo que explica la diferencia cuando difieren.

**Y llegó al panel.** `/flota` gana dos columnas:

- **acceso**, con tres estados que se distinguen a propósito: el grado a secas, el grado marcado
  como heredado cuando nadie declaró nada, y el efectivo CON marca cuando se endureció. Sin ese
  tercero, un `pide` degradado se vería igual que un `prohibido` decidido y la degradación se
  descubriría el día que una sesión no abre.
- **agente**, que es lo que distingue «binario viejo» de «enumerador roto» — las dos causas
  opuestas del mismo síntoma que costaron dos días.

El pie de la página explica que `acceso` y `puedo` son ejes distintos: una columna que aparece sin
explicación se ignora.

**63 sabotajes en la tanda.**

**2026-08-29 (ter) · los tres pasos del operador, y tres errores propios en el camino.**

Los tres quedaron cerrados —el panel ve la flota completa, el watchdog quedó declarado como
ausente, y el binario corre—. Lo que vale la pena registrar son los errores del camino, porque los
tres son de clases distintas y los tres se cazaron **usando** el sistema.

**1 · Se arreglaron TRES de cuatro tools de lectura.** El arreglo del alcance del panel se aplicó a
`fleet_list`, `fleet_metrics` y `fleet_services`; `fleet_sessions` se escribió después y quedó
afuera. **El síntoma fue mudo**: la columna de sesiones del panel vacía, sin error a la vista,
porque el panel ignora a propósito los errores de esa llamada para no borrar la flota de la
pantalla. Una protección propia escondió un bug propio.

La guarda que faltaba no es una prueba por tool: es una sobre **la clase entera**, que enumera las
cuatro y exige que todas funcionen para un `read: all` sin proyecto. Una quinta que se agregue
mañana rompe ahí.

**2 · Y esa prueba, en su primera versión, no cazaba el sabotaje.** Verificaba que la llamada no
diera error. Pero el fallback no da error: para un principal con `ProjectID` vacío devuelve la
lista `[""]` —UN elemento, no cero— así que la guarda de `len == 0` no salta, la consulta corre
sobre un proyecto que no existe, y la tool **devuelve vacío y exitoso**. Se reescribió para exigir
que las cuatro digan haber barrido LOS DOS proyectos. *«No falló» no es «hizo lo que dice».*

**3 · Se copió el `alertmanager.yml` del REPO encima del del SERVIDOR, y se reinició.** El del repo
lleva `chat_id: 0` como marcador —lo reemplaza `preparar.sh` al instalar—, así que quedó una
configuración inválida y el Alertmanager arrancó roto. Lo salvó el respaldo hecho antes de tocar
nada; fueron ~2 minutos con la cadena degradada.

**El repo y el servidor NO son copias.** El repo tiene marcadores donde el servidor tiene secretos,
y esa asimetría está escrita en los comentarios del propio archivo. Regla que queda: en cualquier
archivo de despliegue con secretos, **se edita el del servidor; nunca se copia el del repo encima**.

**Y una regresión propia, cazada antes de que llegara al teléfono:** comentar la ruta de
`MusubiSiempreViva` no la desactiva — la manda al receptor por defecto. Como esa alerta está
SIEMPRE en firing a propósito, habría pasado a notificar por Telegram y al CRM cada 4 horas, para
siempre: la misma alarma eterna, mudada al canal que sí se lee. La salida correcta es un receptor
**`null`**: la alerta se sigue viendo en el Alertmanager y no le llega a nadie. Es el patrón de
kube-prometheus con su Watchdog, y reactivar el dead-man's switch es cambiar una palabra.

**67 sabotajes en la tanda.**

**2026-08-29 (quater) · A44 cerrado: el módulo deja de sólo mirar.**

El bloqueo anotado era el COOLDOWN, y era real. Se llevaba por (política × máquina): dos políticas
sobre `nginx` y `postgres` de la misma máquina caían en la misma fila, así que reiniciar uno
**dejaría muda** a la política del otro durante todo el enfriamiento — y el segundo se quedaría
caído sin que nada actúe, justo por haber actuado sobre el primero. Peor que no tener la política:
da la sensación de que algo vigila.

La **migración 39** recrea `fleet_policy_state` con la clave `(policy, device_id, alcance)`. Se
recrea porque SQLite no sabe cambiar una PRIMARY KEY. La columna se llama `alcance` y no
`servicio` a propósito: representa QUÉ toca la política adentro de la máquina, y lo próximo que se
vigile ahí —un contenedor, un montaje, una interfaz— va a querer el mismo espaciado sin migrar de
nuevo.

**La decisión de seguridad: no existe «reiniciá el que se cayó».** El nombre del servicio lo
REPORTA LA MÁQUINA; sustituirlo dentro de un argv haría que un dato no confiable termine siendo
argumento de algo que el cerebro ejecuta, con la allowlist validada ANTES de saber qué se va a
ejecutar. Sería decoración exactamente en el camino donde no hay una persona mirando. Con el
servicio nombrado, el argv es fijo al validar.

**La bifurcación es de la DECISIÓN, no de la ACCIÓN.** Las políticas de servicio no pasan por las
guardas de la muestra —son de la telemetría del host— y comparten todo lo demás: cooldown,
compuerta del principal, allowlist, bitácora. Dos caminos con reglas distintas para ejecutar es
cómo uno se queda sin una guarda el día que se toca el otro.

Y tres asimetrías que llegan por fin al plano de actuar: **`desconocido` no es `caído`** (no pudo
enumerar ≠ está caído), **un inventario viejo no dispara** (el agente deja de mandarlo a propósito
cuando una fuente falla, así que «sin noticias» es un estado que producimos nosotros), y **un
servicio ausente del inventario no es un servicio caído** (una política que reinicia lo que no
existe se lleva puesto el host donde alguien escribió mal el nombre).

**Una pieza faltaba y sólo apareció al montar el andamiaje:** `config.PolicyConfig` no tenía el
campo `service`. El dominio soportaba políticas de servicio y no había forma de declararlas —
habría quedado una función completa, probada e inalcanzable.

**Y cuatro sabotajes seguidos obligaron a rehacer una prueba, siempre por lo mismo:** el andamiaje
no ejercitaba lo que la prueba decía. Miraba el cooldown (que se escribe DESPUÉS de la compuerta),
después el aviso (que el servidor de prueba no puede emitir sin registro), después usó el principal
equivocado, y por último forzó una frescura que ya estaba. Ninguno era un bug del código: los
cuatro eran pruebas que pasaban por el motivo equivocado, y sólo el sabotaje lo revela.

**84 sabotajes en la tanda.**

---

## Cómo se usa este archivo

1. Al cerrar un slice, **borrar** su línea de la tabla 1. Su texto no se pierde: baja entero a la
   sección 3, con su número y la palabra `CERRADO`, que es lo que permite seguirle la pista.
   **Una fila de la tabla 1 no puede declarar en su celda de estado que el cabo está cerrado**: la
   tabla contesta «¿qué falta?», y una fila cerrada adentro es una respuesta falsa que además
   inutiliza el conteo. El 2026-09-10 eran **21 de 48**, y dos de ellas —A99 y A102— estaban
   ABIERTAS escondidas detrás de la palabra («cerrado; falta el redespliegue»), así que un filtro
   por «cerrado» las borraba y un filtro por «sin cerrado» no las veía. Lo custodia
   `TestNingunaFilaDeLaTabla1SeDeclaraCerrada`, que mira la **cabeza del veredicto** de la columna
   de estado y no la palabra suelta: A31 dice «`VerificarFirma` **falla cerrado**» —el modo de
   fallo de una verificación de firma, no el estado de un cabo— y es el falso positivo que esa
   guarda tiene clavado como control.
2. Al declarar algo fuera de alcance, **agregarlo** a la tabla 1 (con slice) o a la 2 (con razón).
   Un `## Lo que queda fuera` en un spec que no aparezca acá es un cabo suelto de verdad.
3. La tabla 2 no es un cementerio: cada línea dice **bajo qué condición se revisa**.
   Lo custodia `TestNingunaFilaDeLaTabla2EsUnCementerio`, que pide la forma canónica —**Se
   revisa si …** / **cuando …** / **el día que …**— a propósito: una paráfrasis nueva falla en
   vez de pasar, que es lo contrario de lo que hace una lista de palabras. La misma guarda
   cubre la hermana de la regla 1 acá: una fila de la tabla 2 tampoco puede declararse cerrada.
   **Hasta el 2026-09-10 la regla no tenía guarda y seis de veintiuna filas no la cumplían.**
4. **Este archivo cubre el track «Control de flota», no el repo entero — y ahora los vecinos
   tienen el suyo.** El 2026-09-11 gio decidió el alcance: **un registro por track**, no uno solo
   para todo. Se descartó el archivo único porque éste ya pasa las 3900 líneas y sumarle los
   tracks vecinos lo vuelve ilegible, que es otra forma de que un cabo se pierda. Los que existen
   hoy son `specs/riel-local/ABIERTO.md` (prefijo `RL`) y
   `specs/profundidad-derivada-del-diff/ABIERTO.md` (prefijo `PD`); **los números llevan prefijo
   del track** para que una cita no sea ambigua entre archivos. Quien custodia que no falte
   ninguno es `TestLosCabosDeLasCarpetasVecinasEstanContados`, que le pide a CADA carpeta con
   cabos declarados su propio `ABIERTO.md` con al menos tantas filas como cabos — un archivo que
   existe no alcanza: tiene que NOMBRARLOS.
   Leer este archivo como «todo lo abierto de Musubi» sigue siendo el mismo error que dio origen a
   la tabla: creer cubierto lo que nadie miró.
   **Hasta el 2026-09-10 esta regla decía que `specs/riel-local/` «es EL que hoy tiene ítems vivos
   sin registro propio», y era falso en las dos mitades.** Los tres ítems de riel-local declaran su
   razón en el lugar —uno dice «despachado»—, y los ítems vivos sin registro estaban **adentro de
   este mismo track**: ocho, en las dos secciones `Lo que queda fuera` que viven en un `spec.md` y
   no en un `tasks.md` (`flota-alertas-y-politicas`, `flota-shell-interactiva`). Eran invisibles
   porque los DOS agujeros de `TestNingunCaboDeFlotaSeQuedaSinRegistro` se tapaban entre sí: el
   glob miraba sólo `tasks.md` **y** el regex del encabezado rechazaba `## 2 · Lo que queda fuera`.
   Uno de esos ocho declaraba faltante el cooldown persistente, que **A24 cerró con la migración
   33**. La regla señalaba afuera mientras el agujero estaba adentro, que es la forma exacta que
   este archivo persigue.
5. **Los MOTIVOS también caducan.** Tres de los anotados acá resultaron falsos al ir a mirar
   (A21 «habría que tocar el bundle», A13 «verificar contra el relay», A28 «no se puede sin
   instalar un servidor»). Antes de dar por bueno un «no se hizo porque X», verificá X.
6. **El número es la identidad: uno solo por cosa, y para siempre.** Un número nuevo va por encima
   del máximo en uso (hoy **A144** y **B21**) y NO se recicla uno libre: `A6`-`A9`, `A15` y `A16`
   nunca se usaron, y estrenarlos ahora haría que un lector con el archivo viejo en la cabeza lea
   otra cosa. Si un cabo se convierte en otro —de la tabla 1 a la 2, o al revés— la fila nueva dice
   **«(era A33)»** y la vieja se borra: sin esa marca, cada cita del número anterior apunta a la
   nada. Y si al cerrar algo tenés que citarlo, citalo donde se cierra («A70 CERRADO», «cierra
   A13»), que es lo que permite seguir la pista desde un comentario del código.
   Lo custodian `TestNingunNumeroDeRegistroSeUsaDosVeces` y
   `TestUnCaboVivoNoApuntaAUnNumeroQueElRegistroNoDefine`.
