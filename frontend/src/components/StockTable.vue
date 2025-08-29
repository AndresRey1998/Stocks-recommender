<template>
  <div class="card">
    <div class="card-head">
      <h2>Resultados</h2>
      <span class="muted">{{ rows.length }} elementos</span>
    </div>

    <div class="table-wrap">
      <table class="tbl">
        <thead>
          <tr>
            <th class="left">Ticker</th>
            <th class="left">Company</th>
            <th class="right">Target From</th>
            <th class="right">Target To</th>
            <th class="left">Action</th>
            <th class="left">Brokerage</th>
            <th class="left">Rating</th>
            <th class="left">Time</th>
          </tr>
        </thead>

        <tbody>
          <tr
            v-for="it in rows"
            :key="`${it.symbol}|${it.brokerage || ''}|${it.time || ''}`"
          >
            <td class="left strong">{{ it.symbol }}</td>
            <td class="left">{{ it.name }}</td>

            <td class="right mono">{{ money(it.target_from) }}</td>
            <td class="right mono">{{ money(it.target_to) }}</td>

            <td class="left">
              <span class="chip" :class="chipClass(it.action)">{{ it.action || '—' }}</span>
            </td>

            <td class="left">{{ it.brokerage || '—' }}</td>

            <td class="left">
              <template v-if="it.rating_from || it.rating_to">
                {{ it.rating_from || '—' }} <span class="muted">→</span> {{ it.rating_to || '—' }}
              </template>
              <template v-else>—</template>
            </td>

            <td class="left">{{ dateTime(it.time) }}</td>
          </tr>

          <tr v-if="!rows.length">
            <td colspan="8" class="empty">No hay datos para mostrar</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { StockItem } from "../services/api";

const props = defineProps<{ items: StockItem[] }>();

const rows = computed(() =>
  (props.items ?? []).map((it) => ({
    ...it,
    // nos aseguramos que time tenga algo imprimible
    time: it.time ?? null,
  }))
);

function money(n: unknown) {
  if (n === null || n === undefined || typeof n !== "number" || !Number.isFinite(n)) return "—";
  try {
    return new Intl.NumberFormat(undefined, { style: "currency", currency: "USD", maximumFractionDigits: 2 }).format(n);
  } catch {
    return `$${n.toFixed(2)}`;
  }
}

function dateTime(v?: string | null) {
  if (!v) return "—";
  const d = new Date(v);
  if (Number.isNaN(d.getTime())) return v; // si ya viene como texto legible
  return d.toLocaleString();
}

function chipClass(a?: string | null) {
  const s = (a || "").toLowerCase();
  if (s.includes("buy"))  return "chip--buy";
  if (s.includes("sell")) return "chip--sell";
  if (s.includes("hold")) return "chip--hold";
  return "chip--muted";
}
</script>

<style scoped>
.card {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 14px;
  box-shadow: 0 6px 16px rgba(0,0,0,.05);
}
.card-head {
  display:flex; align-items:center; justify-content:space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #f0f0f0;
  background:#fafafa; border-top-left-radius:14px; border-top-right-radius:14px;
}
.card-head h2 { margin:0; font-size: 18px; font-weight: 600; }
.muted { color:#6b7280; }

.table-wrap { overflow:auto; max-height: 70vh; }
.tbl { width: 100%; border-collapse: separate; border-spacing: 0; font-size: 14px; }
thead th {
  position: sticky; top: 0; background: #fafafa; z-index: 1;
  font-weight: 600; color:#4b5563; border-bottom: 1px solid #e5e7eb;
  padding: 10px 12px;
}
tbody td { padding: 10px 12px; border-bottom: 1px solid #f2f2f2; color:#111827; }
tbody tr:hover { background:#fafafa; }
tbody tr:nth-child(even) { background: #fcfcfc; }
.left { text-align:left; }
.right { text-align:right; }
.mono { font-variant-numeric: tabular-nums; }
.strong { font-weight: 600; }

.empty { text-align:center; color:#6b7280; padding: 24px 8px; }

.chip {
  display:inline-flex; align-items:center; gap:6px;
  font-size: 12px; border-radius: 999px; padding: 2px 8px;
  border: 1px solid transparent;
}
.chip--buy   { background:#ecfdf5; color:#065f46; border-color:#a7f3d0; }
.chip--sell  { background:#fef2f2; color:#991b1b; border-color:#fecaca; }
.chip--hold  { background:#fffbeb; color:#92400e; border-color:#fde68a; }
.chip--muted { background:#f3f4f6; color:#374151; border-color:#e5e7eb; }
</style>
