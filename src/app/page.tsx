"use client";

import { useCallback, useEffect, useRef, useState } from "react";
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

interface Piece {
  dx: number;
  dy: number;
  rot: number;
  color: string;
  w: number;
  h: number;
  round: boolean;
  delay: number;
  dur: number;
}

const CONFETTI_COLORS = ["#B3262E", "#E8C97A", "#2E7D55", "#FBF5E9", "#E04A52", "#7BC79A"];

// Confeti que sale en abanico desde el centro de la ruleta y cae.
function makePieces(): Piece[] {
  return Array.from({ length: 72 }, () => {
    const ang = Math.random() * Math.PI * 2;
    const dist = 110 + Math.random() * 280;
    return {
      dx: Math.cos(ang) * dist,
      dy: Math.sin(ang) * dist * 0.7 - 100,
      rot: Math.random() * 720 - 360,
      color: CONFETTI_COLORS[Math.floor(Math.random() * CONFETTI_COLORS.length)],
      w: 6 + Math.random() * 6,
      h: 8 + Math.random() * 10,
      round: Math.random() < 0.25,
      delay: Math.random() * 0.15,
      dur: 2.2 + Math.random() * 1.4,
    };
  });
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
  const [landed, setLanded] = useState(false);
  const [pieces, setPieces] = useState<Piece[]>([]);
  const [origin, setOrigin] = useState({ x: 0, y: 0 });
  const winRef = useRef<HTMLDivElement>(null);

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
        setLanded(false);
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

  // La ruleta frenó: brillo más fuerte, confeti y, un instante después, el resultado.
  function onLand(e: React.TransitionEvent<HTMLDivElement>) {
    if (e.target !== e.currentTarget || landed) return;
    setLanded(true);
    const rect = winRef.current?.getBoundingClientRect();
    if (rect) {
      setOrigin({ x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 });
      setPieces(makePieces());
      setTimeout(() => setPieces([]), 4500);
    }
    setTimeout(() => setSpinning(false), 1100);
  }

  function back() {
    setSpinning(false);
    setGo(false);
    setLanded(false);
    setPieces([]);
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
                <div className="reel-win" ref={winRef} style={{ height: ROW * 3 }}>
                  <div className={`reel-band${landed ? " landed" : ""}`} style={{ top: ROW, height: ROW }} />
                  <div
                    className="reel-strip"
                    style={{ transform: go ? `translateY(-${(reel.length - 2) * ROW}px)` : "translateY(0)" }}
                    onTransitionEnd={onLand}
                  >
                    {reel.map((n, i) => (
                      <div className="reel-item" style={{ height: ROW }} key={i}>
                        {n}
                      </div>
                    ))}
                  </div>
                  <span className="reel-mark l" style={{ top: ROW + ROW / 2 - 10 }} />
                  <span className="reel-mark r" style={{ top: ROW + ROW / 2 - 10 }} />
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
      {pieces.length > 0 && (
        <div className="confetti" aria-hidden="true" style={{ left: origin.x, top: origin.y }}>
          {pieces.map((p, i) => (
            <span
              key={i}
              className="confetti-piece"
              style={
                {
                  width: p.w,
                  height: p.round ? p.w : p.h,
                  background: p.color,
                  borderRadius: p.round ? "50%" : 2,
                  animationDelay: `${p.delay}s`,
                  animationDuration: `${p.dur}s`,
                  "--dx": `${p.dx}px`,
                  "--dy": `${p.dy}px`,
                  "--rot": `${p.rot}deg`,
                } as React.CSSProperties
              }
            />
          ))}
        </div>
      )}
    </Shell>
  );
}
