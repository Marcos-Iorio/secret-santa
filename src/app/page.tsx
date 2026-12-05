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

export default function Home() {
  const [data, setData] = useState<PublicState | null>(null);
  const [loadError, setLoadError] = useState("");
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<Result | null>(null);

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
                    {data?.people.map((p) => (
                      <option key={p.id} value={p.name}>
                        {p.name}
                        {p.done ? " · ya sorteó" : ""}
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
