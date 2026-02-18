export function formatDuration(milliseconds: number): string {
  const totalSeconds = Math.floor(milliseconds / 1000)

  const h = Math.floor(totalSeconds / 3600)
  const m = Math.floor((totalSeconds % 3600) / 60)
  const s = totalSeconds % 60

  if (h > 0) {
    return `${h}h ${m.toString().padStart(2, "0")}m`
  }
  if (m > 0) {
    return `${m}m ${s.toString().padStart(2, "0")}s`
  }
  return `${s}s`
}
