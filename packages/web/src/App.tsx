import { useEffect, useState } from "react";

import useTheme from "../hooks/useTheme";
import Settings from "../pages/Settings";
import Setup from "../pages/Setup";

import { FallingLeaves } from "falling-leaves/react";

import type { Connectivity } from "@celestial-melody/types";

const App = () => {
  const [connectivity, setConnectivity] = useState<Connectivity | null>(null);
  const { colors, isDarkMode } = useTheme();

  useEffect(() => {
    fetch("/api/status")
      .then((res) => res.json())
      .then((status) => setConnectivity(status.connection));
  }, []);

  return connectivity === "connected" ? <Settings /> : <Setup />;
};

export default App;
