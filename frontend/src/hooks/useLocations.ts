import { useQuery } from '@tanstack/react-query';
import { api } from '@/services/api';

export function useLocations() {
  return useQuery({
    queryKey: ['locations'],
    queryFn: () => api.listLocations(),
    staleTime: 5 * 60_000,
  });
}
