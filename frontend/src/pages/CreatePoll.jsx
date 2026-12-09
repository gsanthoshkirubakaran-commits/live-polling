import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api } from "../api";

export default function CreatePoll() {
  const navigate = useNavigate();
  const [question, setQuestion] = useState("");
  const [options, setOptions] = useState(["", ""]);
  const [closesAt, setClosesAt] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const setOption = (i, value) =>
    setOptions(options.map((o, idx) => (idx === i ? value : o)));
  const addOption = () => options.length < 10 && setOptions([...options, ""]);
  const removeOption = (i) =>
    options.length > 2 && setOptions(options.filter((_, idx) => idx !== i));

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");

    const cleaned = options.map((o) => o.trim()).filter(Boolean);
    if (cleaned.length < 2) {
      setError("Add at least 2 options");
      return;
    }

    setLoading(true);
    try {
      await api("/polls", {
        method: "POST",
        auth: true,
        body: {
          question: question.trim(),
          options: cleaned,
          closesAt: closesAt ? new Date(closesAt).toISOString() : null,
        },
      });
      navigate("/");
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="card wide">
      <h1>Create a poll</h1>
      <form onSubmit={handleSubmit}>
        <input
          placeholder="Your question"
          value={question}
          onChange={(e) => setQuestion(e.target.value)}
          maxLength={200}
          required
        />

        {options.map((opt, i) => (
          <div className="option-row" key={i}>
            <input
              placeholder={`Option ${i + 1}`}
              value={opt}
              onChange={(e) => setOption(i, e.target.value)}
              maxLength={100}
            />
            {options.length > 2 && (
              <button type="button" className="ghost" onClick={() => removeOption(i)}>
                ✕
              </button>
            )}
          </div>
        ))}

        {options.length < 10 && (
          <button type="button" className="ghost" onClick={addOption}>
            + Add option
          </button>
        )}

        <label className="muted">
          Close automatically (optional)
          <input
            type="datetime-local"
            value={closesAt}
            onChange={(e) => setClosesAt(e.target.value)}
          />
        </label>

        {error && <p className="error">{error}</p>}
        <button disabled={loading}>{loading ? "Creating..." : "Create poll"}</button>
      </form>
      <p className="muted">
        <Link to="/">← Back to dashboard</Link>
      </p>
    </main>
  );
}