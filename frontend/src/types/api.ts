export interface Envelope<T> {
  success: boolean;
  message: string;
  data?: T;
  meta?: Meta;
  errors?: FieldError[];
}

export interface Meta {
  page: number;
  limit: number;
  total: number;
}

export interface FieldError {
  field: string;
  reason: string;
}

export interface Item {
  id: string;
  sku: string;
  name: string;
  category: string;
  unit: string;
  created_at: string;
  updated_at: string;
  deleted_at?: string | null;
}

export interface ItemInput {
  sku: string;
  name: string;
  category: string;
  unit: string;
}

export interface Location {
  id: string;
  code: string;
  zone: string;
  type: string;
}

export interface StockEntry {
  id: string;
  item_id: string;
  location_id: string;
  qty: number;
  updated_at: string;
  location_code: string;
  location_zone: string;
}

export interface ReceiveInput {
  item_id: string;
  location_id: string;
  qty: number;
}

export interface ListItemsParams {
  search?: string;
  category?: string;
  page?: number;
  limit?: number;
}
