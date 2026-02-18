import { formatDuration } from "@/lib/format-time";

export interface AppEntry {
  name: string;
  duration: number;
  isActive: boolean;
}

interface AppRowProps {
  app: AppEntry;
  rank: number;
  maxDuration: number;
}

const APP_ICONS: Record<string, string> = {
  "VS Code": "{}",
  Chrome: "\u25CB",
  Slack: "#",
  Terminal: ">_",
  Figma: "\u25C7",
  Spotify: "\u266B",
  Finder: "\u2318",
  Notes: "\u2261",
};

export function AppRow({ app, rank, maxDuration }: AppRowProps) {
  const barWidth = maxDuration > 0 ? (app.duration / maxDuration) * 100 : 0;

  return (
    <div className="group flex items-center gap-2 px-3 py-1.5 hover:bg-secondary/50 transition-colors relative">
      <span className="w-4 text-[10px] text-muted-foreground font-mono text-right shrink-0">
        {rank}
      </span>

      <div className="w-5 h-5 rounded bg-secondary flex items-center justify-center shrink-0">
        <span className="text-[10px] text-muted-foreground font-mono leading-none">
          {APP_ICONS[app.name] || "?"}
        </span>
      </div>

      <div className="flex-1 min-w-0">
        <div className="flex items-center justify-between gap-1">
          <div className="flex items-center gap-1.5 min-w-0">
            <span className="text-xs text-foreground truncate font-medium">
              {app.name}
            </span>
            {app.isActive && (
              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 shrink-0 animate-pulse" />
            )}
          </div>
          <span className="text-[11px] font-mono text-muted-foreground tabular-nums shrink-0">
            {formatDuration(app.duration)}
          </span>
        </div>

        <div className="mt-0.5 h-[3px] w-full rounded-full bg-secondary overflow-hidden">
          <div
            className="h-full rounded-full bg-primary/60 transition-all duration-500"
            style={{ width: `${barWidth}%` }}
          />
        </div>
      </div>
    </div>
  );
}
