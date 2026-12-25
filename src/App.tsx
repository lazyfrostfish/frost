import { useEffect } from "react";
import { handleShortcut, init } from "./actions";
import { useApp } from "./store";
import { projectColorStyle } from "./ui/util";
import { TitleBar } from "./components/TitleBar";
import { ToolWindows } from "./components/Workbench";
import { StatusBar } from "./components/StatusBar";
import { Welcome } from "./components/Welcome";
import { DialogLayer } from "./ui/Dialog";
import { MenuLayer } from "./ui/Menu";

export function App() {
  const s = useApp();

  useEffect(() => {
    void init();
    const down = (e: KeyboardEvent) => {
      void handleShortcut(e);
    };
    window.addEventListener("keydown", down);
    return () => window.removeEventListener("keydown", down);
  }, []);

  if (!s.ready) {
    return (
      <div className="wb-splash">
        <div className="wb-splash-spinner" />
      </div>
    );
  }

  return (
    <div className={`wb-root ${s.project ? "has-project" : ""}`} style={s.project ? projectColorStyle(s.project.root) : undefined}>
      {s.project ? (
        <>
          <TitleBar />
          <ToolWindows />
          <StatusBar />
        </>
      ) : (
        <Welcome />
      )}
      <DialogLayer />
      <MenuLayer />
      {s.toast ? <div className="toast" role="status">{s.toast}</div> : null}
    </div>
  );
}
