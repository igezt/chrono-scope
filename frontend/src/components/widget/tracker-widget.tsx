import { WidgetHeader } from "@/components/widget/table/widget-header";
import { AppRow, type AppEntry } from "@/components/widget/table/app-row";

interface TrackerWidgetProps {
  apps: AppEntry[];
}

export function TrackerWidget({ apps }: TrackerWidgetProps) {
  const sorted = [...apps].sort((a, b) => b.duration - a.duration);
  const maxDuration = sorted.length > 0 ? sorted[0].duration : 0;
  const totalDuration = sorted.reduce((sum, app) => sum + app.duration, 0);

  return (
    <div className="w-full h-screen bg-card select-none flex flex-col">
      <WidgetHeader totalDuration={totalDuration} />

      <div className="flex-1 border-t border-border overflow-auto">
        {sorted.map((app, index) => (
          <AppRow
            key={app.name}
            app={app}
            rank={index + 1}
            maxDuration={maxDuration}
          />
        ))}
      </div>

      <div className="border-t border-border px-3 py-2 flex items-center justify-between">
        <span className="text-[10px] text-muted-foreground">
          {apps.length} applications tracked
        </span>
        <span className="text-[10px] text-muted-foreground flex items-center gap-1">
          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" />
          Live
        </span>
      </div>
    </div>
  );
}
