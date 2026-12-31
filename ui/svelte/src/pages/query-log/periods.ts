export const periods = {
  '10m': { text: 'Last 10 minutes', minutes: 10 },
  '1h': { text: 'Last hour', minutes: 60 },
}

export type Period = keyof typeof periods
