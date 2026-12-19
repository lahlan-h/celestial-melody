import { useEffect, useState } from "react";

import useTheme from "../hooks/useTheme";
import Settings from "../pages/Settings";
import Setup from "../pages/Setup";
import SpotifyLogin from "../pages/SpotifyLogin";

import { FallingLeaves } from "falling-leaves/react";

import type { Status } from "@celestial-melody/types";

const App = () => {
  const [status, setStatus] = useState<Status | null>(null);
  const { colors, isDarkMode } = useTheme();

  useEffect(() => {
    fetch("/api/status")
      .then((res) => res.json())
      .then(setStatus);
  }, []);

  if (status?.connection !== "connected") return <Setup />;

  return status.isSpotifyLoggedIn ? <Settings /> : <SpotifyLogin />;
};

export default App;
