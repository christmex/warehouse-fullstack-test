import type {
  Envelope,
  Item,
  ItemInput,
  ListItemsParams,
  Location,
  ReceiveInput,
  StockEntry,
} from '@/types/api';

const BASE = import.meta.env.VITE_API_BASE_URL ?? '/api/v1';

export class ApiError extends Error {
  status: number;
  fieldErrors: { field: string; reason: string }[];
  constructor(message: string, status: number, fieldErrors: { field: string; reason: string }[] = []) {
    super(message);
    this.status = status;
    this.fieldErrors = fieldErrors;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<Envelope<T>> {
  const res = await fetch(BASE + path, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...(init.headers ?? {}) },
  });
  let body: Envelope<T> | undefined;
  try {
    body = (await res.json()) as Envelope<T>;
  } catch {
    throw new ApiError('Invalid response from server', res.status);
  }
  if (!res.ok || !body.success) {
    throw new ApiError(body?.message ?? `HTTP ${res.status}`, res.status, body?.errors ?? []);
  }
  return body;
}

export const api = {
  listItems(params: ListItemsParams = {}) {
    const qs = new URLSearchParams();
    if (params.search) qs.set('search', params.search);
    if (params.category) qs.set('category', params.category);
    if (params.page) qs.set('page', String(params.page));
    if (params.limit) qs.set('limit', String(params.limit));
    const suffix = qs.toString() ? `?${qs.toString()}` : '';
    return request<Item[]>(`/items${suffix}`);
  },
  getItem(id: string) {
    return request<Item>(`/items/${id}`);
  },
  createItem(input: ItemInput) {
    return request<Item>('/items', { method: 'POST', body: JSON.stringify(input) });
  },
  updateItem(id: string, input: ItemInput) {
    return request<Item>(`/items/${id}`, { method: 'PUT', body: JSON.stringify(input) });
  },
  deleteItem(id: string) {
    return request<null>(`/items/${id}`, { method: 'DELETE' });
  },
  getStock(itemId: string) {
    return request<StockEntry[]>(`/stock/${itemId}`);
  },
  receiveStock(input: ReceiveInput) {
    return request<StockEntry>('/stock/receive', {
      method: 'POST',
      body: JSON.stringify(input),
    });
  },
  listLocations() {
    return request<Location[]>('/locations');
  },
};
