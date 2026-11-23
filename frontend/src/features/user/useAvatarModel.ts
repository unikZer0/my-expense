import { useEffect, useState } from 'react';
export function useAvatarModel(url: string) {
  const [failed, setFailed] = useState(false);
  useEffect(() => { setFailed(false); }, [url]);
  return { source: url && !failed ? url : null, onError: () => setFailed(true) };
}
