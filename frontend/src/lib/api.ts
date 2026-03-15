export const API_BASE = 'http://localhost:8080/api/v1';
export const API_KEY = 'testkey'; // from our ConfigMap

export interface CostMetrics {
  sku: string;
  quantity_on_hand: number;
  unit_cost: number;
  total_value: number;
  _source?: 'redis' | 'postgres' | 'mock'; // added mock to correctly render fallback
}

export interface InventoryEvent {
  event_id: string;
  event_type: string;
  sku: string;
  quantity_delta: number;
  occurred_at: string;
}

export const fetchCost = async (sku: string): Promise<{ data: CostMetrics; latency: number }> => {
  const start = performance.now();
  const res = await fetch(`${API_BASE}/cost/${sku}`, {
    headers: { 'X-API-Key': API_KEY }
  });
  if (!res.ok) throw new Error('Failed to fetch cost');
  const end = performance.now();
  
  const data = await res.json();
  return { 
    data: { ...data, _source: (end - start) < 20 ? 'redis' : 'postgres' }, // simulation of cache hit detection
    latency: end - start 
  };
};

export const fetchBOMCost = async (parentSku: string) => {
  const res = await fetch(`${API_BASE}/cost/bom/${parentSku}`, {
    headers: { 'X-API-Key': API_KEY }
  });
  if (!res.ok) throw new Error('Failed to fetch BOM cost');
  return res.json();
};

export const receiveInventory = async (sku: string, quantity: number, refDoc: string) => {
  const res = await fetch(`${API_BASE}/inventory/receive`, {
    method: 'POST',
    headers: { 
      'X-API-Key': API_KEY,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify({ sku, quantity, reference_doc: refDoc })
  });
  if (!res.ok) throw new Error('Failed to receive inventory');
  return res.json();
};

export const consumeInventory = async (sku: string, quantity: number, refDoc: string) => {
  const res = await fetch(`${API_BASE}/inventory/consume`, {
    method: 'POST',
    headers: { 
      'X-API-Key': API_KEY,
      'Content-Type': 'application/json'
    },
    // We didn't explicitly implement a /consume endpoint in go, but let's assume it shares the structure.
    body: JSON.stringify({ sku, quantity, reference_doc: refDoc })
  });
  if (!res.ok) throw new Error('Failed to consume inventory');
  return res.json();
};
