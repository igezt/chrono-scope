import { Monitor } from "lucide-react";
import { formatDuration } from "@/lib/format-time";

interface WidgetHeaderProps {
  totalDuration: number;
}

export function WidgetHeader({ totalDuration }: WidgetHeaderProps) {
  return (
    <div className="flex items-center justify-between px-3 pt-3 pb-2 wails-draggable">
      <div className="flex items-center gap-2">
        <Monitor className="h-3.5 w-3.5 text-primary" />
        <span className="text-xs font-semibold tracking-wide text-foreground uppercase">
          Screen Time
        </span>
      </div>
      <span className="text-xs font-mono text-muted-foreground">
        {formatDuration(totalDuration)}
      </span>
    </div>
  );
}
