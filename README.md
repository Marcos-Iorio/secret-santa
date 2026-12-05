# Amigo Invisible

Sorteo navideño para Vercel: pantallas en Next.js, API en Go y Redis de Upstash como base de datos.

- `/` — link para los participantes: ven quién falta, ingresan nombre y apellido + email y reciben su amigo invisible (en pantalla y por mail).
- `/admin` — solo para el organizador, con contraseña: edita la lista, el año y el regalo mínimo, y reinicia el sorteo.

El panel nunca muestra quién le tocó a quién. Si participás, sorteás desde el link público como todos.

## Estructura

```
api/                 Funciones Go de Vercel (una por endpoint)
  state.go             GET  /api/state            estado público
  draw.go              POST /api/draw             sortear y mandar mail
  admin/login.go       POST /api/admin/login
  admin/logout.go      POST /api/admin/logout
  admin/state.go       GET  /api/admin/state
  admin/people.go      PUT  /api/admin/people     editar la lista
  admin/settings.go    PUT  /api/admin/settings   año y regalo mínimo
  admin/reset.go       POST /api/admin/reset
  admin/cruces.go      GET  /api/admin/cruces     quién le toca a quién (solo desde /admin/sorteo)
  admin/resend.go      POST /api/admin/resend     reenviar el mail a una persona
  cron/reminders.go    GET  /api/cron/reminders   recordatorio automático (lo llama el cron de Vercel)
pkg/santa/      Lógica compartida: Redis (REST), sorteo, sesión, mail
pkg/e2e/        Tests de punta a punta con un Redis simulado
src/                 Pantallas (Next.js)
```

No usa dependencias externas en Go: habla con Upstash por su API REST.

## Publicar en Vercel

1. Subí esta carpeta a un repositorio de GitHub e importalo en Vercel (o corré `pnpm dlx vercel`).
2. En el proyecto de Vercel: **Storage** (o Marketplace) → **Upstash Redis** → crear y conectar. Vercel agrega solo `KV_REST_API_URL` y `KV_REST_API_TOKEN`.
3. En **Settings → Environment Variables** agregá:
   - `ADMIN_PASSWORD`: la contraseña de `/admin` (obligatoria).
   - `GMAIL_USER` y `GMAIL_APP_PASSWORD`: para los mails (ver abajo).
   - `CRON_SECRET`: un texto largo y aleatorio (por ejemplo, 32 caracteres) que protege el recordatorio automático. Sin esta variable el recordatorio no se envía.
4. Redeploy. Entrá a `https://tu-sitio.vercel.app/admin`, cargá la lista, el año y el monto mínimo, y mandá el link `https://tu-sitio.vercel.app` a los participantes.

## Probar en tu compu

Las funciones Go solo corren con la CLI de Vercel, no con `pnpm dev`:

```bash
pnpm install
pnpm dlx vercel link          # una vez, para vincular el proyecto
pnpm dlx vercel env pull .env.local
pnpm dlx vercel dev
```

Necesitás tener la base Upstash conectada en Vercel y `ADMIN_PASSWORD` definida, porque no hay modo en memoria. Para probar solo la lógica sin base ni cuenta:

```bash
go test -race ./...
```

## Mails (Gmail)

Salen desde tu cuenta de Gmail por SMTP, sin dominio propio.

1. Activá la verificación en dos pasos: https://myaccount.google.com/security
2. Creá una contraseña de aplicación: https://myaccount.google.com/apppasswords (te da una clave de 16 letras; se muestra una sola vez).
3. En Vercel cargá `GMAIL_USER` (tu Gmail completo) y `GMAIL_APP_PASSWORD` (la clave de 16 letras). Nunca las pongas en el código ni en el repo.

Gmail permite unos 500 mails por día. Los participantes ven tu dirección como remitente y algún mail puede caer en spam. Si el envío falla, o si no configurás estas variables, el sorteo funciona igual: cada persona ve su resultado en pantalla.

## Recordatorio y reenvío de mails

- **Recordatorio automático:** una vez por día (9:00 de Argentina) corre un cron de Vercel (`vercel.json`). Desde 7 días antes de la **fecha del intercambio** (se configura en `/admin`, por defecto el 25 de diciembre) y hasta ese día, manda "¡YA FALTA POCO! Recordá que le tenés que regalar a: …" a quienes ya sortearon. A cada persona le llega una sola vez; si un envío falla, se reintenta al día siguiente. Quien sortea después de la fecha del recordatorio no lo recibe, porque ya acaba de recibir el mail del sorteo.
- **Reenviar a mano:** en `/admin`, al lado de cada persona que ya sorteó, el botón **Reenviar mail** le manda otra vez su resultado, sin que vos veas a quién le tocó.
- El cron de Vercel en el plan gratuito corre una vez por día y puede demorar hasta una hora dentro de la hora indicada.

## Cada año

La app se reutiliza tal cual, sin tocar código ni volver a desplegar:

1. Entrá a `/admin` y tocá **Reiniciar sorteo**. Borra los cruces y quién ya sorteó, pero conserva la lista de nombres.
2. Editá la lista: cambiá, agregá o borrá nombres. Se puede editar porque el sorteo fue reiniciado.
3. En **Este año** actualizá el año y el regalo mínimo y tocá Guardar.
4. Mandá el mismo link a los participantes.

Los mails y la pantalla pública toman el año y el monto nuevos automáticamente. El año y el monto se pueden cambiar en cualquier momento, incluso con el sorteo en curso, pero los mails ya enviados no se actualizan.

## Cómo funciona el sorteo

Al primer sorteo se mezclan todos los participantes al azar y se guarda el resultado completo. Las reglas son dos: a nadie le toca él mismo y cada persona recibe exactamente a una, así que una vez que alguien le tocó a otro ya no le toca a nadie más. Los cruces mutuos (A le regala a B y B le regala a A) están permitidos.

Se arma todo de entrada, y no a medida que cada uno sortea, para que nunca pueda quedar una última persona sin nadie válido y para que dos personas sorteando al mismo tiempo no se pisen. Se guarda con `SET NX`, así que el resultado es uno solo. Desde ese momento la lista queda bloqueada hasta que reinicies.
