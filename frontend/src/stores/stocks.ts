import { ref } from "vue";
import { getStocks, refreshStocks } from "../services/api";

export function useStocks() {
  const items = ref<any[]>([]);
  const loading = ref(false);
  const q = ref("");

  async function load(offset = 0, limit = 50) {
    loading.value = true;
    try {
      items.value = await getStocks({ q: q.value, limit, offset });
    } finally {
      loading.value = false;
    }
  }

  async function refresh() {
    loading.value = true;
    try {
      await refreshStocks();
      await load();
    } finally {
      loading.value = false;
    }
  }

  return { items, q, load, refresh, loading };
}
