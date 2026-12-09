import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { api, API_URL, getVoterId } from "../api";

export default function PollPage() {
  const { id } = useParams();
  const [poll, setPoll] = useState(null);
  const [counts, setCounts] = useState([]);
  const [live, setLive] = useState(false);
  const [notFound, setNotFound] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  // Which option this browser voted for (stored so a refresh remembers it).
  const [myVote, setMyVote] = useState(() => localStorage.getItem(`voted:${id}`));

  // Load the poll itself (question and options).
  useEffect(() => {
    api(`/polls/${id}`)
      .then(setPoll)
      .catch((err) => (err.status === 404 ? setNotFound(true) : setError(err.message)));
  }, [id]);

    // Open the live stream. The server pushes new totals whenever anyone votes.
  useEffect(() => {
    const stream = new EventSource(`${API_URL}/api/polls/${id}/stream`);
    stream.onopen = () => setLive(true);
    stream.onerror = () => setLive(false); // the browser reconnects automatically
    stream.addEventListener("results", (e) => setCounts(JSON.parse(e.data).counts));
    // The owner closed the poll while we were watching.
    stream.addEventListener("closed", () =>
      setPoll((p) => (p ? { ...p, isOpen: false } : p))
    );
    return () => stream.close(); // runs when leaving the page
  }, [id]);

  // Polls with a closing time close themselves: flip the page at that moment.
  useEffect(() => {
    if (!poll?.isOpen || !poll.closesAt) return;
    const delay = new Date(poll.closesAt) - Date.now();
    if (delay <= 0 || delay > 2147483647) return; // past, or beyond the timer limit
    const timer = setTimeout(
      () => setPoll((p) => (p ? { ...p, isOpen: false } : p)),
      delay
    );
    return () => clearTimeout(timer);
  }, [poll?.isOpen, poll?.closesAt]);

  function remember(value) {
    localStorage.setItem(`voted:${id}`, value);
    setMyVote(value);
  }

  async function vote(optionIndex) {
    setError("");
    setSubmitting(true);
    try {
      const data = await api(`/polls/${id}/vote`, {
        method: "POST",
        body: { optionIndex },
        headers: { "X-Voter-ID": getVoterId() },
      });
      if (data.results) setCounts(data.results.counts);
      remember(String(optionIndex));
    } catch (err) {
      if (err.status === 409) remember("-1"); // already voted from this browser
      else if (err.status === 403) setPoll({ ...poll, isOpen: false });
      else setError(err.message);
    } finally {
      setSubmitting(false);
    }
  }

  if (notFound) {
    return (
      <main className="card">
        <h1>Poll not found</h1>
        <p className="muted">This link may be wrong or the poll was removed.</p>
        <Link to="/">Go home</Link>
      </main>
    );
  }
  if (!poll) {
    return (
      <main className="card">
        <p className="muted">{error || "Loading poll..."}</p>
      </main>
    );
  }

  const total = counts.reduce((sum, n) => sum + n, 0);
  const canVote = poll.isOpen && myVote === null;

  return (
    <main className="card wide">
      <div className="poll-head">
        <span className={live ? "live" : "offline"}>
          {live ? "● Live" : "○ Reconnecting..."}
        </span>
        {!poll.isOpen && <span className="badge closed">Closed</span>}
      </div>

      <h1>{poll.question}</h1>

      {poll.options.map((o) => {
        const n = counts[o.index] ?? 0;
        const pct = total ? Math.round((n / total) * 100) : 0;
        const mine = myVote === String(o.index);
        return (
          <button
            key={o.index}
            className={`result ${mine ? "mine" : ""}`}
            disabled={!canVote || submitting}
            onClick={() => vote(o.index)}
          >
            <span className="bar" style={{ width: `${pct}%` }} />
            <span className="label">
              {o.text}
              {mine && " ✓"}
            </span>
            <span className="count">
              {n} · {pct}%
            </span>
          </button>
        );
      })}

      {error && <p className="error">{error}</p>}
      <p className="muted">
        {total} {total === 1 ? "vote" : "votes"}
        {myVote !== null && " · thanks for voting!"}
        {poll.isOpen && myVote === null && " · tap an option to vote"}
      </p>
      <p className="muted">
        <Link to="/">Create your own poll</Link>
      </p>
    </main>
  );
}