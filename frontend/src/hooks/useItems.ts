import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/services/api';
import type { ItemInput, ListItemsParams } from '@/types/api';

const keys = {
  all: ['items'] as const,
  list: (p: ListItemsParams) => ['items', 'list', p] as const,
  detail: (id: string) => ['items', 'detail', id] as const,
};

export function useItems(params: ListItemsParams) {
  return useQuery({
    queryKey: keys.list(params),
    queryFn: () => api.listItems(params),
  });
}

export function useItem(id: string | undefined) {
  return useQuery({
    queryKey: keys.detail(id ?? ''),
    queryFn: () => api.getItem(id as string),
    enabled: Boolean(id),
  });
}

export function useCreateItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: ItemInput) => api.createItem(input),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.all }),
  });
}

export function useUpdateItem(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (input: ItemInput) => api.updateItem(id, input),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: keys.all });
      qc.invalidateQueries({ queryKey: keys.detail(id) });
    },
  });
}

export function useDeleteItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.deleteItem(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.all }),
  });
}
