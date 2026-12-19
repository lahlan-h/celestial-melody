import { useEffect, useState } from "react";

import useTheme from "../hooks/useTheme";
import EnterPin from "../pages/EnterPin";
import LinkSpotify from "../pages/LinkSpotify";
import Settings from "../pages/Settings";
import Setup from "../pages/Setup";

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

  if (status === null) return null;

  if (status.connection !== "connected") return <Setup />;

  if (!status.isUnlocked) return <EnterPin />;

  return status.isSpotifyLoggedIn ? <Settings /> : <LinkSpotify />;
};

export default App;
