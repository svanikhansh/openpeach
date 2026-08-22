import { useEffect, useState } from 'react';

const FRAMES = ['.', '..', '...'];

export function useTuiLoading(active: boolean): string {
  const [frame, setFrame] = useState(0);

  useEffect(() => {
    if (!active) {
      setFrame(0);
      return;
    }

    const interval = setInterval(() => {
      setFrame((value) => (value + 1) % FRAMES.length);
    }, 180);
    return () => clearInterval(interval);
  }, [active]);

  return FRAMES[frame];
}
