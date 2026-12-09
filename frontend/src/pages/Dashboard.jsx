import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api";
import { useAuth } from "../AuthContext";

export default function Dashboard() {
  const { user, logout } = useAuth();
  const [polls, setPolls] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [copied, setCopied] = useState("");

  useEffect(() => {
    api("/polls", { auth: true })
      .then(setPolls)
      .catch((err) => {
        // Expired or invalid token: send the user back to login.
        if (err.status === 401) logout();
        else setError(err.message);
      })
      .finally(() => setLoading(false));
  }, []);

  async function closePoll(id) {
    try {
      await api(`/polls/${id}/close`, { method: "POST", auth: true });
      setPolls(polls.map((p) => (p.id === id ? { ...p, closed: true, isOpen: false } : p)));
    } catch (err) {
      setError(err.message);
    }
  }

  async function copyLink(id) {
    await navigator.clipboard.writeText(`${window.location.origin}/poll/${id}`);
    setCopied(id);
    setTimeout(() => setCopied(""), 2000);
  }

  return (
    <main className="page">
      <header className="topbar">
        <h1>Hi, {user.name}</h1>
        <div className="actions">
          <Link to="/create" className="btn">+ New poll</Link>
          <button className="ghost" onClick={logout}>Log out</button>
        </div>
      </header>

      {error && <p className="error">{error}</p>}
      {loading && <p className="muted">Loading your polls...</p>}
      {!loading && polls.length === 0 && (
        <p className="muted">No polls yet. Create your first one!</p>
      )}

      {polls.map((p) => (
        <section className="poll-item" key={p.id}>
          <div>
            <h3>{p.question}</h3>
            <p className="muted">
              {p.options.length} options ·{" "}
              <span className={p.isOpen ? "badge open" : "badge closed"}>
                {p.isOpen ? "Open" : "Closed"}
              </span>
              {p.closesAt && p.isOpen && (
                <> · closes {new Date(p.closesAt).toLocaleString()}</>
              )}
            </p>
          </div>
          <div className="actions">
            <button className="ghost" onClick={() => copyLink(p.id)}>
              {copied === p.id ? "Copied!" : "Copy link"}
            </button>
            {p.isOpen && (
              <button className="ghost" onClick={() => closePoll(p.id)}>Close</button>
            )}
          </div>
        </section>
      ))}
    </main>
  );
}