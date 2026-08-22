import { useEffect, useState } from 'react';

// 10 steps × 40ms = 400ms total — snappy, never blocks input.
export const REVEAL_STEPS = 10;
export const REVEAL_INTERVAL_MS = 40;
export const REVEAL_TOTAL_MS = REVEAL_STEPS * REVEAL_INTERVAL_MS;

export function useStartupReveal(): number {
  const [step, setStep] = useState(0);

  useEffect(() => {
    const interval = setInterval(() => {
      setStep((current) => (current >= REVEAL_STEPS ? current : current + 1));
    }, REVEAL_INTERVAL_MS);
    return () => clearInterval(interval);
  }, []);

  return step / REVEAL_STEPS;
}
