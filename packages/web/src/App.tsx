import { useEffect, useState } from "react";
import type { Connectivity } from "@celestial-melody/types";

const Setup = () => {
  return <h1>Setup</h1>;
};

const Settings = () => {
  return <h1>Settings </h1>;
};

const App = () => {
  const [mode, setMode] = useState<Connectivity | null>(null);

  useEffect(() => {
    fetch("/api/status")
      .then((res) => res.json())
      .then((status) => setMode(status.connection));
  }, []);

  if (mode === null) return <p>Loading ...</p>;
  if (mode === "disconnected") return <Setup />;

  return <Settings />;
};

export default App;
