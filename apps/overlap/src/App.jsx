import { useEffect, useRef, useState } from "react";
import { playClick, playTick, playToss } from "./sound.js";

const SECONDS = 30;
const RUN_KEY = "overlap-run";
const NAME_KEY = "overlap-name";
const HOLES = [
  { tier: "deep", points: 100, label: "Deep cut" },
  { tier: "uncommon", points: 60, label: "Uncommon" },
  { tier: "familiar", points: 30, label: "Familiar" },
  { tier: "obvious", points: 10, label: "Obvious" }
];

async function api(path, options = {}) {
  const response = await fetch(path, {
    ...options,
    headers: { "Content-Type": "application/json", ...(options.headers || {}) }
  });
  const body = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(body.error || "Something went wrong");
    error.status = response.status;
    throw error;
  }
  return body;
}

function shareCode() {
  const match = window.location.pathname.match(/^\/s\/([a-z0-9]+)$/);
  return match ? match[1] : "";
}

export default function App() {
  const [phase, setPhase] = useState("loading");
  const [run, setRun] = useState(null);
  const [day, setDay] = useState("");
  const [archive, setArchive] = useState([]);
  const [board, setBoard] = useState([]);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState(false);
  const [starting, setStarting] = useState(false);
  const shared = shareCode();

  async function loadBoard() {
    const today = await api("/api/today");
    setDay(today.today || today.day);
    setArchive(today.archive || []);
    setBoard(today.board);
    return today;
  }

  useEffect(() => {
    function onClick(event) {
      const button = event.target.closest("button");
      if (!button || button.disabled) return;
      playClick();
    }
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, []);

  useEffect(() => {
    let cancel = false;
    (async () => {
      try {
        if (shared) {
          const found = await api(`/api/runs/${shared}`);
          if (cancel) return;
          setRun(found);
          setPhase("results");
          return;
        }
        await loadBoard();
        const saved = sessionStorage.getItem(RUN_KEY);
        if (!saved) {
          if (!cancel) setPhase("home");
          return;
        }
        const existing = await api(`/api/runs/${saved}`);
        if (cancel) return;
        setRun(existing);
        setPhase(existing.done ? "results" : "answer");
      } catch {
        sessionStorage.removeItem(RUN_KEY);
        if (!cancel) setPhase(shared ? "missing" : "home");
      }
    })();
    return () => {
      cancel = true;
    };
  }, [shared]);

  async function start(playDay) {
    setError("");
    setStarting(true);
    try {
      const created = await api("/api/runs", {
        method: "POST",
        body: JSON.stringify({
          name: localStorage.getItem(NAME_KEY) || "",
          day: typeof playDay === "string" ? playDay : ""
        })
      });
      sessionStorage.setItem(RUN_KEY, created.code);
      setRun(created);
      setPhase("answer");
    } catch (err) {
      setError(err.message);
    } finally {
      setStarting(false);
    }
  }

  async function saveName(value) {
    const name = value.trim();
    if (!run || name === run.name || (name === "" && run.name === "Player")) return;
    try {
      const next = await api(`/api/runs/${run.code}/name`, {
        method: "POST",
        body: JSON.stringify({ name })
      });
      setRun(next);
      localStorage.setItem(NAME_KEY, next.name === "Player" ? "" : next.name);
      loadBoard().catch(() => {});
    } catch (err) {
      setError(err.message);
    }
  }

  async function submit(raw) {
    try {
      const next = await api(`/api/runs/${run.code}/answers`, {
        method: "POST",
        body: JSON.stringify({ answer: raw })
      });
      setRun(next);
      setPhase("reveal");
    } catch (err) {
      if (err.status === 409) {
        const next = await api(`/api/runs/${run.code}`);
        setRun(next);
        setPhase(next.done ? "results" : "reveal");
        return;
      }
      throw err;
    }
  }

  function continueRun() {
    if (run.done) {
      loadBoard().catch(() => {});
      setPhase("results");
      return;
    }
    setPhase("answer");
  }

  function playAgain() {
    sessionStorage.removeItem(RUN_KEY);
    setRun(null);
    setCopied(false);
    if (shared) {
      window.location.assign("/");
      return;
    }
    loadBoard().then(() => setPhase("home")).catch((err) => setError(err.message));
  }

  async function copyScore() {
    try {
      await navigator.clipboard.writeText(scoreText(run));
      setCopied(true);
    } catch {
      setCopied(false);
      setError(scoreText(run));
    }
  }

  if (phase === "loading") {
    return <Frame><p className="lede">Loading today's overlap…</p></Frame>;
  }
  if (phase === "missing") {
    return (
      <Frame>
        <section className="stage home">
          <p className="mark">Overlap</p>
          <h1>That score isn't here.</h1>
          <a className="primary link" href="/">Play today</a>
        </section>
      </Frame>
    );
  }
  if (phase === "home") {
    return (
      <Frame>
        <section className="stage home">
          <p className="mark">Overlap</p>
          <h1>Two categories. One answer.</h1>
          <p className="lede">Seven prompts. Thirty seconds. Rarer answers fly farther.</p>
          <HoleLegend />
          <button className="start" type="button" onClick={() => start(day)} disabled={starting}>
            {starting ? "…" : "Play today"}
          </button>
          {error && <p className="error">{error}</p>}
          <DayList archive={archive} starting={starting} onPlay={start} />
          <Board day={day} board={board} />
        </section>
      </Frame>
    );
  }

  const round = phase === "reveal" ? run.answers[run.answers.length - 1].round : run.answers.length;
  const prompt = run.prompts[Math.min(round, run.prompts.length - 1)];

  return (
    <Frame>
      <header className="bar">
        <p className="mark">Overlap</p>
        <p className="round">{phase === "results" ? run.day : `${run.day} · Round ${round + 1} of ${run.prompts.length}`}</p>
        <div className="scores"><span className="live">{run.name} <strong>{run.score}</strong></span></div>
      </header>

      {phase === "answer" && (
        <section key={`${run.code}-${round}`} className="stage">
          <AnswerTurn
            prompt={prompt}
            onSubmit={submit}
          />
        </section>
      )}

      {phase === "reveal" && (
        <section key={`reveal-${round}`} className="stage reveal">
          <Categories prompt={run.prompts[run.answers[run.answers.length - 1].round]} />
          <Alley land={landOf(run.answers[run.answers.length - 1])} />
          <ResultCard side={run.answers[run.answers.length - 1]} />
          <button className="primary" type="button" onClick={continueRun}>
            {run.done ? "See your score" : "Next round"}
          </button>
        </section>
      )}

      {phase === "results" && (
        <section className="stage reveal">
          <p className="kicker">{run.done ? run.day : "In progress"}</p>
          <h1>{run.score}</h1>
          {run.done && <p className="marks">{run.answers.map(markFor).join("")}</p>}
          {!shared && run.done ? (
            <input
              className="name-line"
              aria-label="Your name"
              maxLength={24}
              placeholder="Add your name"
              defaultValue={run.name === "Player" ? "" : run.name}
              onBlur={(event) => saveName(event.target.value)}
            />
          ) : (
            <p className="lede">{run.name}</p>
          )}
          <ol className="log">
            {run.answers.map((answer) => (
              <li key={answer.round}>
                <span>Round {answer.round + 1}</span>
                <span>{answer.a} × {answer.b}</span>
                <span>{answer.canonical || answer.raw || "—"}</span>
                <span className={`hole-pill pill-${answer.recognized ? answer.tier : "miss"}`}>
                  {answer.recognized ? answer.points : "Short"}
                </span>
              </li>
            ))}
          </ol>
          <div className="actions">
            {run.done && <button className="primary" type="button" onClick={copyScore}>{copied ? "Copied" : "Copy score"}</button>}
            <button className="ghost" type="button" onClick={playAgain}>{shared ? "Play today" : "Play again"}</button>
          </div>
          {error && <p className="error">{error}</p>}
          {!shared && <Board day={day || run.day} board={board} />}
        </section>
      )}
    </Frame>
  );
}

function Frame({ children }) {
  return (
    <>
      <div className="arcade" aria-hidden="true" />
      <main className="shell">{children}</main>
    </>
  );
}

function DayList({ archive, starting, onPlay }) {
  if (!archive.length) return null;
  return (
    <section className="days">
      <h2>Thirty days</h2>
      <ul>
        {archive.map((item) => (
          <li key={item.date}>
            <button type="button" onClick={() => onPlay(item.date)} disabled={starting}>
              <span>{item.date}</span>
              <strong>{item.title}</strong>
              {item.today ? <em>Today</em> : null}
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Board({ day, board }) {
  return (
    <section className="today">
      <h2>Today{day ? ` · ${day}` : ""}</h2>
      {board.length === 0 ? (
        <p className="fine">No finished scores yet.</p>
      ) : (
        <ol className="board">
          {board.map((entry) => (
            <li key={entry.code}>
              <a href={`/s/${entry.code}`}>{entry.name}</a>
              <strong>{entry.score}</strong>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}

function Categories({ prompt }) {
  return (
    <div className="categories">
      <h2 className="sr-only">{prompt.line}</h2>
      <p>{prompt.a}</p>
      <span aria-hidden="true">×</span>
      <p>{prompt.b}</p>
    </div>
  );
}

function AnswerTurn({ prompt, onSubmit }) {
  const [value, setValue] = useState("");
  const [left, setLeft] = useState(SECONDS);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const valueRef = useRef("");
  const done = useRef(false);
  const onSubmitRef = useRef(onSubmit);
  onSubmitRef.current = onSubmit;

  useEffect(() => {
    const end = Date.now() + SECONDS * 1000;
    let shown = SECONDS;
    const id = window.setInterval(() => {
      const remain = Math.max(0, end - Date.now());
      const next = Math.ceil(remain / 1000);
      setLeft(next);
      if (!done.current && next !== shown) {
        shown = next;
        if (next < SECONDS) playTick(next <= 5);
      }
      if (remain <= 0 && !done.current) {
        done.current = true;
        setBusy(true);
        onSubmitRef.current(valueRef.current).catch((err) => {
          done.current = false;
          setBusy(false);
          setError(err.message);
        });
      }
    }, 100);
    return () => window.clearInterval(id);
  }, []);

  function send(event) {
    event.preventDefault();
    if (done.current) return;
    done.current = true;
    setBusy(true);
    setError("");
    onSubmit(valueRef.current).catch((err) => {
      done.current = false;
      setBusy(false);
      setError(err.message);
    });
  }

  return (
    <section className="card play">
      <div className="who">
        <p className="kicker">Your answer</p>
        <p className={left <= 5 ? "clock low" : "clock"} aria-live="polite">{left}s</p>
      </div>
      <div className="timer" aria-hidden="true">
        <span />
      </div>
      <Categories prompt={prompt} />
      <Alley land="aim" />
      <form onSubmit={send}>
        <label className="sr-only" htmlFor="answer">Your answer</label>
        <input
          id="answer"
          value={value}
          autoFocus
          autoComplete="off"
          autoCapitalize="words"
          maxLength={80}
          placeholder="One answer that fits both"
          onChange={(event) => {
            valueRef.current = event.target.value;
            setValue(event.target.value);
          }}
        />
        <button className="primary" type="submit" disabled={busy}>{busy ? "Saving…" : "Submit answer"}</button>
        {error && <p className="error dark">{error}</p>}
      </form>
    </section>
  );
}

function ResultCard({ side }) {
  const corrected = side.recognized && side.raw && side.raw.toLowerCase() !== side.canonical.toLowerCase();
  return (
    <article className="result solo">
      {side.recognized ? (
        <>
          <h2>{side.canonical}</h2>
          <p className={`tier tier-${side.tier}`}>{tierLabel(side.tier)}</p>
          {corrected && <p className="fine">Counted as {side.canonical}.</p>}
          <p className="gain">+{side.points}</p>
        </>
      ) : side.empty ? (
        <>
          <h2>—</h2>
          <p className="miss">No answer locked in.</p>
          <p className="gain">+0</p>
        </>
      ) : (
        <>
          <h2>{side.raw}</h2>
          <p className="miss">This demo doesn't recognize that answer. It may still be valid.</p>
          {side.examples?.length > 0 && <p className="examples">Other possible answers: {side.examples.join(", ")}.</p>}
          <p className="gain">+0</p>
        </>
      )}
    </article>
  );
}

function tierLabel(tier) {
  return HOLES.find((hole) => hole.tier === tier)?.label || tier;
}

function landOf(side) {
  return side.recognized ? side.tier : "miss";
}

function HoleLegend() {
  const nearToFar = [...HOLES].reverse();
  return (
    <div className="legend">
      {nearToFar.map((hole) => (
        <div key={hole.tier} className={`ring ring-${hole.tier}`}>
          <strong>{hole.points}</strong>
          <span>{hole.label}</span>
        </div>
      ))}
    </div>
  );
}

function Alley({ land }) {
  const tossed = useRef(false);
  useEffect(() => {
    if (land === "aim" || tossed.current) return;
    tossed.current = true;
    playToss(land);
  }, [land]);

  const hole = HOLES.find((item) => item.tier === land);
  const note = land === "aim"
    ? "The near hole is the obvious answer. The far hole is the one almost nobody says."
    : land === "miss"
      ? "Short of the board."
      : `${hole.label} · ${hole.points}`;
  return (
    <div className={land === "aim" ? "alley" : "alley tossed"} data-land={land}>
      <p className="sr-only">{note}</p>
      <div className="lane" aria-hidden="true">
        <div className="strip">
          {HOLES.map((item) => (
            <div key={item.tier} className={`hole hole-${item.tier}${land === item.tier ? " hit" : ""}`}>
              <span>{item.points}</span>
            </div>
          ))}
          <div className="flight">
            <span className="shadow" />
            <span className="bag" />
          </div>
        </div>
      </div>
      <p className="alley-note">{note}</p>
    </div>
  );
}

function markFor(answer) {
  if (!answer.recognized) return "💨";
  if (answer.tier === "deep") return "🐋";
  if (answer.tier === "uncommon") return "🦑";
  if (answer.tier === "familiar") return "🐟";
  return "🫧";
}

function scoreText(run) {
  const marks = run.answers.map(markFor);
  const best = ["🐋", "🦑", "🐟", "🫧"].find((mark) => marks.includes(mark)) || "💨";
  return `Overlap ${run.day} ${best}\n${run.score}\n\n${marks.join("")}`;
}
