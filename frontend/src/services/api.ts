import axios from "axios";
const base = import.meta.env.VITE_API_BASE || "http://localhost:8080";

export type StockItem = {
  id?: number | string;
  symbol: string;
  name: string;
  price?: number | null;
  target_from?: number | string | null;
  target_to?: number | string | null;
  action?: string | null;
  brokerage?: string | null;
  rating_from?: string | null;
  rating_to?: string | null;
  time?: string | null;       
  event_time?: string | null; 
  source?: string | null;
};

export async function getStocks(params: { q?: string; limit?: number; offset?: number } = {}) {
  const { q = "", limit = 50, offset = 0 } = params;
  const { data } = await axios.get(`${base}/api/stocks`, { params: { q, limit, offset } });
  const items: StockItem[] = Array.isArray(data?.items) ? data.items : [];

  // normaliza "time" y deja números listos para mostrar/ordenar
  const fixNum = (v: unknown): number | null => {
    if (v === null || v === undefined) return null;
    if (typeof v === "number") return Number.isFinite(v) ? v : null;
    if (typeof v === "string") {
      const s = v.trim().replace(/^\s*US\$\s*/i, "").replace(/US\$\s*$/i, "").replace(/\./g, "").replace(",", ".");
      const n = Number(s);
      return Number.isFinite(n) ? n : null;
    }
    return null;
  };

  return items.map((it) => ({
    ...it,
    time: it.time ?? it.event_time ?? null,
    target_from: fixNum(it.target_from),
    target_to: fixNum(it.target_to ?? it.price),
    price: fixNum(it.price),
  }));
}

export async function refreshStocks() {
  await axios.post(`${base}/api/refresh`);
}
