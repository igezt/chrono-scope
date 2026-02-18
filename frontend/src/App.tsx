// import "./App.css";
// import { TrackerWidget } from "./components/widget/tracker-widget";

// const SAMPLE_APPS = [
//   { name: "VS Code", duration: 7823, isActive: true },
//   { name: "Chrome", duration: 5412, isActive: false },
//   { name: "Slack", duration: 3205, isActive: false },
//   { name: "Terminal", duration: 2187, isActive: false },
//   { name: "Figma", duration: 1854, isActive: false },
//   { name: "Spotify", duration: 1340, isActive: false },
//   { name: "Finder", duration: 423, isActive: false },
//   { name: "Notes", duration: 218, isActive: false },
// ];

// function App() {
//   return (
//     <main className="min-h-screen bg-background">
//       <TrackerWidget apps={SAMPLE_APPS} />
//     </main>
//   );
// }

// export default App;

import "./App.css";
import { useEffect, useMemo, useRef, useState } from "react";
import { TrackerWidget } from "./components/widget/tracker-widget";

// ✅ use the generated binding you showed
import { GetUsages } from "../wailsjs/go/main/App"; // <-- adjust path/name to your actual generated file
import { internal } from "../wailsjs/go/models";

// If your TrackerWidget expects this shape:
type AppEntry = {
  name: string;
  duration: number; // keep in ms if your widget treats it as ms
  isActive: boolean;
};

function App() {
  const [usages, setUsages] = useState<internal.Usage[]>([]);
  const inFlightRef = useRef(false);

  useEffect(() => {
    let cancelled = false;

    const fetchUsages = async () => {
      if (inFlightRef.current) return;
      inFlightRef.current = true;

      try {
        const result = await GetUsages();
        if (!cancelled) setUsages(result ?? []);
      } catch (e) {
        // optional: console.error(e);
      } finally {
        inFlightRef.current = false;
      }
    };

    // initial fetch immediately
    fetchUsages();

    const id = window.setInterval(fetchUsages, 1000); // 1s polling
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, []);

  // Convert backend Usage[] -> widget apps[]
  const apps: AppEntry[] = useMemo(() => {
    return usages.map((u) => ({
      name: u.Key ?? "",
      duration: u.MillisecondsElapsed ?? 0,
      isActive: false, // ✅ make all false first as you said
    }));
  }, [usages]);

  return (
    <main className="min-h-screen bg-background">
      <TrackerWidget apps={apps} />
    </main>
  );
}

export default App;
