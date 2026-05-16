import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/services/api';
import type { ReceiveInput } from '@/types/api';

const keys = {
  byItem: (itemId: string) => ['stock', 'item', itemId] as const,
};

export function useStockByItem(itemId: string | undefined) {
  return useQuery({
    queryKey: keys.byItem(itemId ?? ''),
    queryFn: () => api.getStock(itemId as string),
    enabled: Boolean(itemId),
  });
}

export function useReceiveStock(itemId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: ReceiveInput) => api.receiveStock(input),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.byItem(itemId) }),
  });
}
