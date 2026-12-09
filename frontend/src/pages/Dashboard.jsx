import { useAuth } from "../AuthContext";

export default function Dashboard() {
  const { user, logout } = useAuth();
  return (
    <main className="card">
      <h1>Hi, {user.name}</h1>
      <p className="muted">Your polls will appear here.</p>
      <button onClick={logout}>Log out</button>
    </main>
  );
}