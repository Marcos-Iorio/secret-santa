"use client";

import { useCallback, useEffect, useState } from "react";
import { Shell } from "@/components/Shell";
import { formatMoney } from "@/lib/format";

interface Row {
  id: string;
  name: string;
  done: boolean;
}
interface AdminState {
  settings: { year: number; minAmount: number; eventDate: string };
  locked: boolean;
  people: Row[];
}

// "2027-12-25" (menos N días) → "18 de diciembre". Si la fecha no es válida, "—".
function fmtDay(iso: string, minusDays = 0): string {
  const d = new Date(iso + "T12:00:00");
  if (Number.isNaN(d.getTime())) return "—";
  d.setDate(d.getDate() - minusDays);
  return d.toLocaleDateString("es-AR", { day: "numeric", month: "long" });
}

async function api(path: string, method: string, body?: unknown) {
  const r = await fetch(path, {
    method,
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
    cache: "no-store",
  });
  const j = await r.json().catch(() => ({}));
  return { ok: r.ok, status: r.status, data: j };
}

export default function Admin() {
  const [phase, setPhase] = useState<"loading" | "login" | "panel" | "error">("loading");
  const [loadError, setLoadError] = useState("");
  const [state, setState] = useState<AdminState | null>(null);
  const [people, setPeople] = useState<Row[]>([]);
  const [year, setYear] = useState("");
  const [min, setMin] = useState("");
  const [eventDate, setEventDate] = useState("");
  const [sendingId, setSendingId] = useState("");
  const [password, setPassword] = useState("");
  const [newName, setNewName] = useState("");
  const [loginError, setLoginError] = useState("");
  const [peopleMsg, setPeopleMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [setMsg, setSetMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [copied, setCopied] = useState(false);

  const load = useCallback(async () => {
    const r = await api("/api/admin/state", "GET");
    if (r.status === 401) return setPhase("login");
    if (!r.ok) {
      setLoadError(r.data.error ?? `No pudimos cargar el panel (error ${r.status}).`);
      return setPhase("error");
    }
    const s = r.data as AdminState;
    setState(s);
    setPeople(s.people);
    setYear(String(s.settings.year));
    setMin(String(s.settings.minAmount));
    setEventDate(s.settings.eventDate);
    setPhase("panel");
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function login(e: React.FormEvent) {
    e.preventDefault();
    setLoginError("");
    const r = await api("/api/admin/login", "POST", { password });
    if (!r.ok) return setLoginError(r.data.error ?? "No se pudo entrar.");
    setPassword("");
    load();
  }

  async function logout() {
    await api("/api/admin/logout", "POST");
    setState(null);
    setPhase("login");
  }

  function addPerson() {
    const nm = newName.trim().replace(/\s+/g, " ");
    if (!nm) return setPeopleMsg({ ok: false, text: "Escribí un nombre y apellido." });
    setPeople([...people, { id: crypto.randomUUID(), name: nm, done: false }]);
    setNewName("");
    setPeopleMsg(null);
  }

  async function savePeople() {
    const r = await api("/api/admin/people", "PUT", { people: people.map(({ id, name }) => ({ id, name })) });
    if (!r.ok) return setPeopleMsg({ ok: false, text: r.data.error ?? "No se pudo guardar." });
    setPeopleMsg({ ok: true, text: "Lista guardada." });
    load();
  }

  async function saveSettings() {
    const r = await api("/api/admin/settings", "PUT", { year: Number(year), minAmount: Number(min), eventDate });
    if (!r.ok) return setSetMsg({ ok: false, text: r.data.error ?? "No se pudo guardar." });
    setSetMsg({ ok: true, text: "Guardado." });
    load();
  }

  // Reenvía a esa persona su mail del resultado, sin que el organizador vea a quién le tocó.
  async function resend(p: Row) {
    if (!confirm(`¿Reenviar el mail a ${p.name}?`)) return;
    setSendingId(p.id);
    setPeopleMsg(null);
    const r = await api("/api/admin/resend", "POST", { id: p.id });
    setSendingId("");
    setPeopleMsg(
      r.ok
        ? { ok: true, text: `Mail reenviado a ${p.name}.` }
        : { ok: false, text: r.data.error ?? "No se pudo reenviar." },
    );
  }

  async function reset() {
    if (!confirm("Esto borra todos los sorteos hechos hasta ahora. Los que ya recibieron su mail no se enteran. ¿Reiniciar?")) return;
    const r = await api("/api/admin/reset", "POST");
    if (!r.ok) return setPeopleMsg({ ok: false, text: r.data.error ?? "No se pudo reiniciar." });
    setPeopleMsg({ ok: true, text: "Sorteo reiniciado." });
    load();
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(window.location.origin);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      /* el link está visible igual */
    }
  }

  const right =
    phase === "panel" ? (
      <button className="btn-outline" onClick={logout}>
        Salir
      </button>
    ) : undefined;

  if (phase === "loading") {
    return (
      <Shell>
        <p className="lead">Cargando…</p>
      </Shell>
    );
  }

  if (phase === "error") {
    return (
      <Shell>
        <div className="card login">
          <h2>No pudimos cargar el panel</h2>
          <p className="error" role="alert">{loadError}</p>
          <p className="muted">
            Si el error habla de la base de datos, revisá que Upstash Redis esté conectado al proyecto en Vercel y
            hacé un Redeploy.
          </p>
          <button className="btn" onClick={() => { setPhase("loading"); load(); }}>
            Reintentar
          </button>
        </div>
      </Shell>
    );
  }

  if (phase === "login") {
    return (
      <Shell>
        <form className="card login" onSubmit={login}>
          <h2>Panel del organizador</h2>
          <div className="field">
            <label htmlFor="pw">Contraseña</label>
            <input
              id="pw"
              className="input"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
          {loginError && <p className="error" role="alert">{loginError}</p>}
          <button type="submit" className="btn">
            Entrar
          </button>
        </form>
      </Shell>
    );
  }

  const locked = state?.locked ?? false;
  const done = people.filter((p) => p.done).length;
  const link = typeof window !== "undefined" ? window.location.origin : "";

  return (
    <Shell right={right}>
      <main className="stack" style={{ gap: 24 }}>
        <div className="top" style={{ alignItems: "flex-end" }}>
          <div>
            <p className="eyebrow" style={{ marginBottom: 6 }}>Panel del organizador · solo vos</p>
            <h1 className="h1" style={{ fontSize: 44 }}>Tu lista</h1>
          </div>
          <p className="lead" style={{ maxWidth: "none" }}>
            <strong style={{ color: "#FBF5E9" }}>{done}</strong> de <strong style={{ color: "#FBF5E9" }}>{people.length}</strong> ya sortearon
          </p>
        </div>

        <div className="admin-grid">
          <section className="card tight admin-main">
            <h2>Participantes</h2>
            <div className="add-row">
              <div className="field">
                <label htmlFor="nn">Agregar nombre y apellido</label>
                <input
                  id="nn"
                  className="input"
                  placeholder="Nombre Apellido"
                  autoComplete="off"
                  disabled={locked}
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                  onKeyDown={(e) => e.key === "Enter" && addPerson()}
                />
              </div>
              <button className="btn sm" disabled={locked} onClick={addPerson}>
                Agregar
              </button>
            </div>

            <ul className="list">
              {people.map((p) => (
                <li className="row" key={p.id}>
                  <input
                    aria-label="Nombre"
                    value={p.name}
                    disabled={locked}
                    onChange={(e) => setPeople(people.map((x) => (x.id === p.id ? { ...x, name: e.target.value } : x)))}
                  />
                  <span className={`status${p.done ? " on" : ""}`}>{p.done ? "Ya sorteó" : "Pendiente"}</span>
                  {p.done && (
                    <button className="mini-btn" disabled={sendingId === p.id} onClick={() => resend(p)}>
                      {sendingId === p.id ? "Enviando…" : "Reenviar mail"}
                    </button>
                  )}
                  {!locked && (
                    <button
                      className="icon-btn"
                      aria-label={`Borrar ${p.name}`}
                      onClick={() => setPeople(people.filter((x) => x.id !== p.id))}
                    >
                      <svg width="16" height="16" viewBox="0 0 16 16" fill="none" aria-hidden="true">
                        <path d="M3 3 L13 13 M13 3 L3 13" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                      </svg>
                    </button>
                  )}
                </li>
              ))}
            </ul>

            {peopleMsg && (
              <p className={peopleMsg.ok ? "ok" : "error"} role="status">
                {peopleMsg.text}
              </p>
            )}
            {locked ? (
              <p className="muted">El sorteo ya empezó, así que la lista no se puede editar. Reiniciá el sorteo para cambiarla.</p>
            ) : (
              <button className="btn sm" onClick={savePeople}>
                Guardar lista
              </button>
            )}
          </section>

          <aside className="admin-side">
            <div className="card tight">
              <h2>Este año</h2>
              <div className="set-row">
                <div className="field">
                  <label htmlFor="yr">Navidad</label>
                  <input id="yr" className="input" inputMode="numeric" value={year} onChange={(e) => setYear(e.target.value)} />
                </div>
                <div className="field">
                  <label htmlFor="mn">Regalo mínimo ($)</label>
                  <input id="mn" className="input" inputMode="numeric" value={min} onChange={(e) => setMin(e.target.value)} />
                </div>
              </div>
              <div className="field">
                <label htmlFor="ev">Fecha del intercambio</label>
                <input id="ev" className="input" type="date" value={eventDate} onChange={(e) => setEventDate(e.target.value)} />
              </div>
              <p className="muted">
                Todos van a ver: Navidad {year}, regalo mínimo {Number(min) >= 0 && min !== "" ? formatMoney(Number(min)) : "—"}.
              </p>
              <p className="muted">
                Recordatorio automático: el <strong>{fmtDay(eventDate, 7)}</strong>, una semana antes, a las 9:00. Le
                llega a quienes ya sortearon.
              </p>
              {setMsg && (
                <p className={setMsg.ok ? "ok" : "error"} role="status">
                  {setMsg.text}
                </p>
              )}
              <button className="btn sm" onClick={saveSettings}>
                Guardar
              </button>
            </div>

            <div className="share">
              <h2>Link para los participantes</h2>
              <p>Mandalo por WhatsApp o mail. Ese link no da acceso a este panel.</p>
              <div className="url">{link}</div>
              <button className="btn-outline" onClick={copyLink}>
                {copied ? "Copiado" : "Copiar link"}
              </button>
            </div>

            <div className="card tight">
              <h2>Ver sorteo</h2>
              <p className="muted">
                Muestra quién le regala a quién. Está en una página aparte para que no lo veas sin querer.
              </p>
              <a
                className="btn-outline"
                href="/admin/sorteo"
                style={{ display: "inline-flex", alignItems: "center", justifyContent: "center", textDecoration: "none", color: "#B3262E", borderColor: "#B3262E" }}
              >
                Entrar a ver los cruces
              </a>
            </div>

            <button className="btn-outline" onClick={reset}>
              Reiniciar sorteo
            </button>
          </aside>
        </div>
      </main>
    </Shell>
  );
}
