<template>
  <div class="min-h-screen bg-slate-100 py-8 px-4 flex flex-col items-center">
    <div class="w-full max-w-2xl space-y-6">
      <!-- Brand Header -->
      <div class="text-center space-y-2">
        <div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-gradient-to-br from-rose-700 to-red-900 text-white shadow-lg">
          <Truck class="w-7 h-7" />
        </div>
        <h1 class="text-2xl font-bold text-slate-900">Lacak Pengiriman Barang</h1>
        <p class="text-sm text-slate-500">
          Masukkan Nomor Resi (<span class="font-mono">TRK-...</span>) atau Nomor Surat Jalan (<span class="font-mono">SJ-...</span>).
        </p>
      </div>

      <!-- Search Form -->
      <form @submit.prevent="searchTracking" class="bg-white rounded-2xl shadow-sm border border-slate-200 p-4 flex flex-col sm:flex-row gap-2.5">
        <input
          v-model="codeInput"
          type="text"
          placeholder="Contoh: TRK-1A2B3C4D atau SJ-20261202-ABCD"
          class="flex-1 px-4 py-2.5 border border-slate-300 rounded-xl text-sm font-mono focus:ring-2 focus:ring-rose-500 focus:border-transparent outline-none"
        />
        <button
          type="submit"
          :disabled="loading"
          class="inline-flex items-center justify-center gap-2 px-6 py-2.5 bg-rose-700 hover:bg-rose-800 text-white text-sm font-bold rounded-xl disabled:opacity-60 cursor-pointer"
        >
          <Loader2 v-if="loading" class="w-4 h-4 animate-spin" />
          <Search v-else class="w-4 h-4" />
          <span>Lacak</span>
        </button>
      </form>

      <!-- Error State -->
      <div v-if="errorMsg" class="bg-red-50 border border-red-200 rounded-2xl p-5 text-center text-sm text-red-700">
        {{ errorMsg }}
      </div>

      <!-- Result Card -->
      <div v-if="result" class="bg-white rounded-2xl shadow-sm border border-slate-200 overflow-hidden">
        <div class="p-6 border-b border-slate-100 flex flex-wrap items-start justify-between gap-4">
          <div>
            <p class="text-xs font-bold text-slate-400 uppercase tracking-wider">
              {{ result.company_name || 'UD DUO SRIKANDI' }}
            </p>
            <h2 class="text-xl font-black text-slate-900 font-mono mt-0.5">{{ result.shipment_number }}</h2>
            <p class="text-xs font-mono text-indigo-700 mt-0.5">Resi: {{ result.tracking_code }}</p>
          </div>
          <span class="px-3 py-1 rounded-full text-xs font-bold border" :class="statusBadgeClass(result.status)">
            {{ statusLabel(result.status) }}
          </span>
        </div>

        <div class="p-6 space-y-6">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 bg-slate-50 rounded-xl p-4 border border-slate-200 text-xs">
            <div class="space-y-1">
              <p class="text-slate-400 font-bold uppercase text-[10px]">Penerima</p>
              <p class="font-bold text-sm text-slate-900">{{ result.recipient_name }}</p>
              <p class="text-slate-600">{{ result.destination_address || '-' }}</p>
            </div>
            <div class="space-y-1">
              <p class="text-slate-400 font-bold uppercase text-[10px]">Kurir / Armada</p>
              <p class="font-bold text-sm text-slate-900">{{ result.courier_name || 'Armada Internal' }}</p>
              <p v-if="result.driver_name" class="text-slate-600">Sopir: {{ result.driver_name }}</p>
              <p v-if="result.vehicle_number" class="text-slate-600">Kendaraan: {{ result.vehicle_number }}</p>
              <p v-if="result.estimated_arrival" class="text-slate-600">
                Estimasi Tiba: {{ formatDateOnly(result.estimated_arrival) }}
              </p>
            </div>
          </div>

          <!-- Items Summary -->
          <div>
            <h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider mb-2">Rincian Barang</h3>
            <div class="divide-y divide-slate-100 border border-slate-200 rounded-xl overflow-hidden text-sm">
              <div
                v-for="(item, idx) in result.items"
                :key="idx"
                class="px-4 py-2.5 flex items-center justify-between gap-2 bg-white"
              >
                <div>
                  <div class="font-semibold text-slate-800">{{ item.product_name }}</div>
                  <div class="text-xs font-mono text-slate-400">{{ item.sku }}</div>
                </div>
                <div class="text-right text-xs">
                  <span class="font-bold text-slate-700">{{ item.quantity_sent }} unit</span>
                  <span v-if="item.quantity_returned > 0" class="block text-rose-600 font-semibold">
                    Kembali: {{ item.quantity_returned }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Timeline -->
          <div>
            <h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider mb-3">Riwayat Perjalanan</h3>
            <div class="space-y-4 border-l-2 border-slate-200 pl-4 ml-2">
              <div v-for="(log, idx) in result.tracking_logs" :key="idx" class="relative">
                <span
                  class="w-3 h-3 rounded-full absolute -left-[23px] top-1.5 ring-4 ring-white"
                  :class="idx === 0 ? 'bg-rose-600' : 'bg-slate-300'"
                ></span>
                <div class="bg-slate-50 border border-slate-200 rounded-xl p-3.5">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase border" :class="statusBadgeClass(log.status)">
                      {{ statusLabel(log.status) }}
                    </span>
                    <span class="text-[11px] text-slate-400">{{ formatDateTime(log.created_at) }}</span>
                  </div>
                  <p v-if="log.location" class="text-xs font-semibold text-slate-700 mt-1.5 flex items-center gap-1">
                    <MapPin class="w-3.5 h-3.5 text-rose-500" />
                    {{ log.location }}
                  </p>
                  <p class="text-sm text-slate-700 mt-1">{{ log.description }}</p>
                  <div v-if="log.proof_image_url" class="mt-2">
                    <a :href="resolveImageUrl(log.proof_image_url)" target="_blank">
                      <img
                        :src="resolveImageUrl(log.proof_image_url)"
                        alt="Bukti Pengiriman"
                        class="h-28 rounded-lg border border-slate-200 object-cover"
                      />
                    </a>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import { Truck, Search, Loader2, MapPin } from '@lucide/vue'

const route = useRoute()
const router = useRouter()

const apiBase = import.meta.env.VITE_API_BASE_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : '')
const resolveImageUrl = (url?: string): string => {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:')) return url
  return `${apiBase}${url}`
}

const codeInput = ref('')
const loading = ref(false)
const errorMsg = ref('')
const result = ref<any>(null)

const fetchTracking = async (code: string) => {
  const trimmed = code.trim()
  if (!trimmed) return
  loading.value = true
  errorMsg.value = ''
  result.value = null
  try {
    const res = await axios.get(`${apiBase}/public/track/${encodeURIComponent(trimmed)}`)
    result.value = res.data
  } catch (err: any) {
    errorMsg.value = err?.response?.data?.error || 'Nomor resi atau surat jalan tidak ditemukan.'
  } finally {
    loading.value = false
  }
}

const searchTracking = () => {
  const trimmed = codeInput.value.trim()
  if (!trimmed) return
  router.replace(`/track/${encodeURIComponent(trimmed)}`)
  fetchTracking(trimmed)
}

const statusLabel = (status: string) => {
  switch (status) {
    case 'PREPARING': return 'Disiapkan di Gudang'
    case 'IN_TRANSIT': return 'Dalam Pengiriman'
    case 'DELIVERED': return 'Terkirim / Diterima'
    case 'PARTIAL_RETURN': return 'Sebagian Barang Kembali'
    case 'RETURNED': return 'Barang Kembali Penuh'
    case 'CANCELLED': return 'Dibatalkan'
    default: return status
  }
}

const statusBadgeClass = (status: string) => {
  switch (status) {
    case 'PREPARING': return 'bg-amber-50 text-amber-700 border-amber-200'
    case 'IN_TRANSIT': return 'bg-blue-50 text-blue-700 border-blue-200'
    case 'DELIVERED': return 'bg-emerald-50 text-emerald-700 border-emerald-200'
    case 'PARTIAL_RETURN': return 'bg-orange-50 text-orange-700 border-orange-200'
    case 'RETURNED': return 'bg-rose-50 text-rose-700 border-rose-200'
    default: return 'bg-slate-100 text-slate-600 border-slate-200'
  }
}

const formatDateTime = (raw?: string) => {
  if (!raw) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  }).format(new Date(raw))
}

const formatDateOnly = (raw?: string) => {
  if (!raw) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric'
  }).format(new Date(raw))
}

onMounted(() => {
  const paramCode = (route.params.code as string) || ''
  if (paramCode) {
    codeInput.value = paramCode
    fetchTracking(paramCode)
  }
})
</script>
