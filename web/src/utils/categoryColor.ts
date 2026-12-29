const palette = [
  { background: '#fce8e6', foreground: '#a63b32' },
  { background: '#e5f3ed', foreground: '#26704c' },
  { background: '#e8edfb', foreground: '#4059a6' },
  { background: '#f8edda', foreground: '#93651e' },
  { background: '#f1e8f7', foreground: '#765093' },
  { background: '#e0f1f3', foreground: '#28747d' },
  { background: '#f8e6ef', foreground: '#9b4268' },
  { background: '#e8f0df', foreground: '#58773d' },
  { background: '#eee8e2', foreground: '#76614c' },
  { background: '#e4ecf1', foreground: '#486477' },
  { background: '#f2e7df', foreground: '#99613d' },
  { background: '#e9e9f4', foreground: '#5d5c8f' },
]

export function categoryColor(name: string) {
  let hash = 2166136261
  for (const character of name.trim().toLowerCase()) {
    hash ^= character.codePointAt(0) ?? 0
    hash = Math.imul(hash, 16777619)
  }
  const color = palette[(hash >>> 0) % palette.length]!
  return { backgroundColor: color.background, color: color.foreground }
}
