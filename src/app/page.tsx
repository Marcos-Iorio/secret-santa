"use client";

import { useCallback, useEffect, useState } from "react";
import { Gift, Shell } from "@/components/Shell";
import { formatMoney } from "@/lib/format";

interface PublicState {
  settings: { year: number; minAmount: number };
  started: boolean;
  people: { id: string; name: string; done: boolean }[];
}
interface Result {
  from: string;
  to: string;
  email: string;
  emailed: boolean;
  already: boolean;
}

const ROW = 64; // alto de cada nombre en la ruleta (px)

// Tira de nombres para la animación: muchos nombres mezclados y, al final, el que te tocó.
function buildReel(others: string[], target: string): string[] {
  const base = others.length ? others : [target];
  const out: string[] = [];
  while (out.length < 34) out.push(...[...base].sort(() => Math.random() - 0.5));
  out.push(target);
  return out;
}

export default function Home() {
  const [data, setData] = useState<PublicState | null>(null);
  const [loadError, setLoadError] = useState("");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<Result | null>(null);
  const [reel, setReel] = useState<string[]>([]);
  const [spinning, setSpinning] = useState(false);
  const [go, setGo] = useState(false);

  // Arranca la ruleta un instante después de mostrarla; si algo falla, se corta sola.
  useEffect(() => {
    if (!spinning) return;
    const start = setTimeout(() => setGo(true), 80);
    const fallback = setTimeout(() => setSpinning(false), 7500);
    return () => {
      clearTimeout(start);
      clearTimeout(fallback);
    };
  }, [spinning]);

  const load = useCallback(async () => {
    try {
      const r = await fetch("/api/state", { cache: "no-store" });
      if (!r.ok) throw new Error();
      setData(await r.json());
      setLoadError("");
    } catch {
      setLoadError("No pudimos cargar la lista. Probá de nuevo en un momento.");
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      const r = await fetch("/api/draw", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name, email }),
      });
      const j = await r.json();
      if (!r.ok) {
        setError(j.error ?? "Algo salió mal.");
      } else {
        const names = (data?.people ?? []).map((p) => p.name).filter((n) => n !== j.from && n !== j.to);
        const reduce = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
        setReel(buildReel(names, j.to));
        setGo(false);
        setSpinning(!j.already && !reduce);
        setResult(j);
        load();
      }
    } catch {
      setError("No pudimos conectar. Probá de nuevo.");
    } finally {
      setBusy(false);
    }
  }

  function back() {
    setSpinning(false);
    setGo(false);
    setResult(null);
    setName("");
    setEmail("");
  }

  const total = data?.people.length ?? 0;
  const pending = data ? data.people.filter((p) => !p.done).length : 0;
  const min = data ? formatMoney(data.settings.minAmount) : "";

  return (
    <Shell>
      <main className="stack" style={{ gap: 32 }}>
        <div className="cols">
          <section className="col stack" style={{ flexBasis: 380 }}>
            <p className="eyebrow">Navidad {data?.settings.year ?? ""}</p>
            <h1 className="h1">Descubrí a quién le toca tu regalo</h1>
            <p className="lead">
              Ingresá tu nombre y apellido y tu email. Te va a tocar una persona distinta de vos y te mandamos el
              resultado por mail. Nadie más lo ve.
            </p>
            {data && (
              <div className="chips">
                <span className="chip-gold">Regalo mínimo: {min}</span>
              </div>
            )}

            <div className="panel">
              <div className="panel-head">
                <h2>Quién falta sortear</h2>
                {data && (
                  <span>
                    {pending} de {total}
                  </span>
                )}
              </div>
              {loadError && <p className="error" role="alert">{loadError}</p>}
              {data && total === 0 && <p className="hint">Todavía no hay nadie en la lista.</p>}
              <ul className="pills">
                {data?.people.map((p) => (
                  <li key={p.id}>
                    <button
                      type="button"
                      className={`pill${p.done ? " done" : ""}`}
                      disabled={p.done}
                      onClick={() => {
                        setName(p.name);
                        setError("");
                      }}
                    >
                      {p.name}
                    </button>
                  </li>
                ))}
              </ul>
              <p className="hint">Elegí tu nombre en el formulario o tocalo acá.</p>
            </div>
          </section>

          <section className="col">
            {!result ? (
              <form className="card" onSubmit={submit}>
                <div className="card-title">
                  <Gift />
                  <h2>Tu sorteo</h2>
                </div>
                <div className="field">
                  <label htmlFor="nm">Nombre y apellido</label>
                  <select
                    id="nm"
                    className="input"
                    value={name}
                    onChange={(e) => {
                      setName(e.target.value);
                      setError("");
                    }}
                  >
                    <option value="">Elegí tu nombre de la lista</option>
                    {data?.people
                      .filter((p) => !p.done)
                      .map((p) => (
                        <option key={p.id} value={p.name}>
                          {p.name}
                        </option>
                      ))}
                  </select>
                </div>
                <div className="field">
                  <label htmlFor="em">Email</label>
                  <input
                    id="em"
                    className="input"
                    type="email"
                    autoComplete="email"
                    placeholder="tu@email.com"
                    value={email}
                    onChange={(e) => {
                      setEmail(e.target.value);
                      setError("");
                    }}
                  />
                </div>
                {error && <p className="error" role="alert">{error}</p>}
                <button type="submit" className="btn" disabled={busy}>
                  {busy ? "Sorteando…" : "Sortear mi amigo invisible"}
                </button>
              </form>
            ) : spinning ? (
              <div className="card center" aria-live="polite">
                <Gift size={44} />
                <h2>Sorteando…</h2>
                <div className="reel-win" style={{ height: ROW * 3 }}>
                  <div
                    className="reel-strip"
                    style={{ transform: go ? `translateY(-${(reel.length - 2) * ROW}px)` : "translateY(0)" }}
                    onTransitionEnd={() => setTimeout(() => setSpinning(false), 700)}
                  >
                    {reel.map((n, i) => (
                      <div className="reel-item" style={{ height: ROW }} key={i}>
                        {n}
                      </div>
                    ))}
                  </div>
                  <div className="reel-band" style={{ top: ROW, height: ROW }} />
                </div>
                <button type="button" className="btn-link" style={{ color: "#5a4636" }} onClick={() => setSpinning(false)}>
                  Ver resultado ya
                </button>
              </div>
            ) : (
              <div className="stack pop" style={{ gap: 16 }}>
                <div className="card center">
                  <Gift size={56} />
                  <p className="muted" style={{ fontSize: 16 }}>
                    {result.already ? `Hola de nuevo, ${result.from}. Tu papá noel invisible es` : `Listo, ${result.from}. Tu papá noel invisible es`}
                  </p>
                  <p className="big-name">{result.to}</p>
                  <p className="muted">
                    Regalo mínimo: <strong>{min}</strong>
                  </p>
                  {result.emailed && (
                    <p className="muted">
                      Te lo mandamos por mail a <strong>{result.email}</strong>.
                    </p>
                  )}
                  {!result.emailed && !result.already && (
                    <p className="muted">No pudimos enviarte el mail, así que anotá el nombre ahora.</p>
                  )}
                  <p className="muted">Guardá el secreto hasta el día del intercambio.</p>
                </div>
                <button className="btn-outline" onClick={back}>
                  Volver
                </button>
              </div>
            )}
          </section>
        </div>
      </main>
    </Shell>
  );
}
