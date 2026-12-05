"use client";

import { useState } from "react";
import { Shell } from "@/components/Shell";

interface Pair {
  from: string;
  to: string;
  done: boolean;
}

// Los cruces NO se piden al cargar la página: solo cuando tocás "Mostrar cruces".
export default function Sorteo() {
  const [phase, setPhase] = useState<"gate" | "loading" | "shown">("gate");
  const [pairs, setPairs] = useState<Pair[]>([]);
  const [started, setStarted] = useState(false);
  const [error, setError] = useState("");

  async function show() {
    setError("");
    setPhase("loading");
    try {
      const r = await fetch("/api/admin/cruces", { cache: "no-store" });
      const j = await r.json().catch(() => ({}));
      if (r.status === 401) {
        setError("Tu sesión venció. Entrá de nuevo al panel con tu contraseña.");
        return setPhase("gate");
      }
      if (!r.ok) {
        setError(j.error ?? `No pudimos cargar los cruces (error ${r.status}).`);
        return setPhase("gate");
      }
      setPairs(j.pairs ?? []);
      setStarted(!!j.started);
      setPhase("shown");
    } catch {
      setError("No pudimos conectar. Probá de nuevo.");
      setPhase("gate");
    }
  }

  function hide() {
    setPairs([]);
    setPhase("gate");
  }

  const right = (
    <a className="btn-outline" href="/admin" style={{ display: "inline-flex", alignItems: "center", textDecoration: "none" }}>
      Volver al panel
    </a>
  );

  return (
    <Shell right={right}>
      <main className="stack" style={{ gap: 24 }}>
        <div>
          <p className="eyebrow" style={{ marginBottom: 6 }}>Panel del organizador · solo vos</p>
          <h1 className="h1" style={{ fontSize: 44 }}>Ver sorteo</h1>
        </div>

        {phase !== "shown" ? (
          <div className="card" style={{ maxWidth: 560 }}>
            <h2>¿Querés ver los cruces?</h2>
            <p className="muted">
              Acá se ve quién le regala a quién, incluido lo que te toca a vos. Si todavía querés que sea sorpresa,
              no lo abras. Sirve, por ejemplo, para ayudar a alguien que perdió su mail.
            </p>
            {error && <p className="error" role="alert">{error}</p>}
            <button className="btn" disabled={phase === "loading"} onClick={show}>
              {phase === "loading" ? "Cargando…" : "Mostrar cruces"}
            </button>
          </div>
        ) : (
          <div className="card tight" style={{ maxWidth: 640, boxShadow: "none" }}>
            <h2>Cruces</h2>
            {!started || pairs.length === 0 ? (
              <p className="muted">Todavía no hay sorteo: se arma cuando la primera persona sortea.</p>
            ) : (
              <ul className="list">
                {pairs.map((p) => (
                  <li className="row" key={p.from} style={{ padding: "12px 14px" }}>
                    <span style={{ flex: 1, minWidth: 0, fontWeight: 700 }}>
                      {p.from} <span style={{ color: "#B3262E" }}>→</span> {p.to}
                    </span>
                    <span className={`status${p.done ? " on" : ""}`}>{p.done ? "Ya sorteó" : "Pendiente"}</span>
                  </li>
                ))}
              </ul>
            )}
            <button className="btn-outline" style={{ borderColor: "#B3262E", color: "#B3262E" }} onClick={hide}>
              Ocultar cruces
            </button>
          </div>
        )}
      </main>
    </Shell>
  );
}
