<template>
  <div class="page">
    <h1 class="title">Stocks Recommender</h1>

    <div class="toolbar">
      <input
        v-model="q"
        class="input"
        placeholder="Buscar…"
        @keyup.enter="load"
      />
      <button class="btn" :disabled="loading" @click="doRefresh">
        {{ loading ? 'Actualizando…' : 'Refrescar' }}
      </button>
    </div>

    <StocksTable :items="items" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import StocksTable from "./components/StockTable.vue";
import { getStocks, refreshStocks } from "./services/api";

const q = ref("");
const items = ref<any[]>([]);
const loading = ref(false);

async function load() {
  items.value = await getStocks({ q: q.value, limit: 50, offset: 0 });
}

async function doRefresh() {
  loading.value = true;
  try {
    await refreshStocks();
    setTimeout(load, 900);
  } finally {
    setTimeout(() => (loading.value = false), 900);
  }
}

onMounted(load);
</script>

<style scoped>
.page { max-width: 1100px; margin: 0 auto; padding: 18px; }
.title { font-size: 32px; font-weight: 800; margin: 0 0 12px; }
.toolbar { display:flex; gap:10px; margin: 12px 0 18px; }
.input {
  width: 300px; padding: 8px 10px;
  border: 1px solid #d1d5db; border-radius: 8px; outline: none;
}
.input:focus { border-color: #111827; }
.btn {
  padding: 8px 12px; border-radius: 8px; border: 1px solid #111827;
  background: #111827; color: #fff; cursor: pointer;
}
.btn:disabled { opacity: .6; cursor: not-allowed; }
</style>
