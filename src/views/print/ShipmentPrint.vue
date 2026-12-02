<template>
  <div class="bg-slate-100 min-h-screen p-3 sm:p-6 md:p-8 flex flex-col items-center print:p-0 print:bg-white text-slate-900">
    <div v-if="loading" class="py-16 flex flex-col items-center gap-3 text-slate-500 print:hidden">
      <Loader2 class="w-8 h-8 animate-spin text-rose-700" />
      <span class="text-sm font-medium">Memuat Surat Jalan...</span>
    </div>

    <div v-else-if="shipment" class="w-full max-w-4xl space-y-5">
      <!-- Action Bar -->
      <div class="bg-white p-4 rounded-2xl shadow-sm border border-slate-200 flex flex-wrap items-center justify-between gap-3 print:hidden">
        <div class="flex items-center gap-2">
          <router-link
            to="/dashboard/shipments/management"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 text-xs font-semibold text-slate-700 bg-slate-100 hover:bg-slate-200 rounded-xl"
          >
            <ArrowLeft class="w-4 h-4" />
            <span>Kembali</span>
          </router-link>
          <span class="text-xs font-bold text-rose-800 bg-rose-50 px-2.5 py-1 rounded-lg border border-rose-200 font-mono">
            {{ shipment.shipment_number }}
          </span>
        </div>

        <button
          @click="doPrint"
          class="inline-flex items-center gap-2 px-5 py-2 text-xs sm:text-sm font-bold text-white bg-gradient-to-r from-rose-700 to-red-800 hover:from-rose-600 hover:to-red-700 rounded-xl shadow-md cursor-pointer"
        >
          <Printer class="w-4 h-4" />
          <span>Cetak Surat Jalan / Simpan PDF</span>
        </button>
      </div>

      <!-- Printable Sheet -->
      <div class="bg-white text-black font-sans p-6 sm:p-10 rounded-2xl shadow-xl border border-slate-200 print:border-0 print:shadow-none print:rounded-none">
        <!-- Kop Surat -->
        <div class="border-b-4 border-double border-slate-900 pb-5 mb-6 flex flex-col sm:flex-row justify-between items-start gap-4">
          <div class="space-y-1 max-w-md">
            <div class="flex items-center gap-2">
              <div class="w-8 h-8 rounded-lg bg-slate-900 text-white flex items-center justify-center font-black text-sm">
                DS
              </div>
              <h2 class="text-2xl font-black uppercase tracking-wider text-slate-950">
                {{ company.name || 'UD DUO SRIKANDI' }}
              </h2>
            </div>
            <p class="text-xs text-slate-600">{{ company.address }}</p>
            <p class="text-xs text-slate-600">
              <span v-if="company.phone">Telp: {{ company.phone }}</span>
              <span v-if="company.email" class="ml-2">Email: {{ company.email }}</span>
            </p>
          </div>

          <div class="text-left sm:text-right">
            <h1 class="text-xl font-black uppercase tracking-widest text-slate-900">SURAT JALAN</h1>
            <p class="text-sm font-mono font-bold text-slate-800 mt-1">{{ shipment.shipment_number }}</p>
            <p class="text-xs font-mono text-slate-600">Resi / Tracking: {{ shipment.tracking_code }}</p>
            <p class="text-xs text-slate-500 mt-0.5">Tanggal: {{ formatDate(shipment.CreatedAt) }}</p>
          </div>
        </div>

        <!-- Info Penerima & Kurir -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-6 mb-6 text-xs">
          <div class="border border-slate-300 rounded-lg p-3.5 space-y-1">
            <p class="font-bold uppercase text-slate-500 text-[10px]">Kepada Yth. (Penerima)</p>
            <p class="font-bold text-sm text-slate-900">{{ shipment.recipient_name }}</p>
            <p v-if="shipment.recipient_phone">Telp: {{ shipment.recipient_phone }}</p>
            <p class="text-slate-700">{{ shipment.destination_address || '-' }}</p>
          </div>

          <div class="border border-slate-300 rounded-lg p-3.5 space-y-1">
            <p class="font-bold uppercase text-slate-500 text-[10px]">Informasi Pengiriman</p>
            <p><span class="text-slate-500">Kurir / Ekspedisi:</span> <strong>{{ shipment.courier_name || 'Armada Internal' }}</strong></p>
            <p v-if="shipment.driver_name"><span class="text-slate-500">Sopir / Kurir:</span> <strong>{{ shipment.driver_name }}</strong></p>
            <p v-if="shipment.vehicle_number"><span class="text-slate-500">No. Kendaraan:</span> <strong>{{ shipment.vehicle_number }}</strong></p>
            <p v-if="shipment.invoice"><span class="text-slate-500">Ref. Faktur:</span> <strong class="font-mono">{{ shipment.invoice.invoice_number }}</strong></p>
          </div>
        </div>

        <!-- Tabel Barang -->
        <table class="w-full border-collapse border border-slate-400 text-xs mb-6">
          <thead>
            <tr class="bg-slate-100">
              <th class="border border-slate-400 px-3 py-2 text-center w-10">No</th>
              <th class="border border-slate-400 px-3 py-2 text-left">SKU</th>
              <th class="border border-slate-400 px-3 py-2 text-left">Nama Barang</th>
              <th class="border border-slate-400 px-3 py-2 text-center w-24">Qty Dikirim</th>
              <th class="border border-slate-400 px-3 py-2 text-center w-24">Qty Kembali</th>
              <th class="border border-slate-400 px-3 py-2 text-left">Keterangan</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item, index) in shipment.items" :key="item.ID">
              <td class="border border-slate-400 px-3 py-2 text-center">{{ index + 1 }}</td>
              <td class="border border-slate-400 px-3 py-2 font-mono">{{ item.product?.sku }}</td>
              <td class="border border-slate-400 px-3 py-2 font-semibold">{{ item.product?.name }}</td>
              <td class="border border-slate-400 px-3 py-2 text-center font-bold">{{ item.quantity_sent }}</td>
              <td class="border border-slate-400 px-3 py-2 text-center">{{ item.quantity_returned || '-' }}</td>
              <td class="border border-slate-400 px-3 py-2">{{ item.notes || '-' }}</td>
            </tr>
          </tbody>
        </table>

        <div v-if="shipment.notes" class="mb-6 text-xs border border-slate-300 rounded-lg p-3 bg-slate-50">
          <span class="font-bold">Catatan:</span> {{ shipment.notes }}
        </div>

        <p class="text-[11px] text-slate-600 mb-10">
          Lacak status pengiriman secara online di: <span class="font-mono font-semibold">{{ trackingUrl }}</span>
        </p>

        <!-- Tanda Tangan -->
        <div class="grid grid-cols-3 gap-6 text-center text-xs pt-4">
          <div>
            <p class="font-semibold">Bagian Gudang,</p>
            <div class="h-20"></div>
            <p class="border-t border-slate-400 pt-1">( ___________________ )</p>
          </div>
          <div>
            <p class="font-semibold">Pengirim / Kurir,</p>
            <div class="h-20"></div>
            <p class="border-t border-slate-400 pt-1">( {{ shipment.driver_name || '___________________' }} )</p>
          </div>
          <div>
            <p class="font-semibold">Penerima Barang,</p>
            <div class="h-20"></div>
            <p class="border-t border-slate-400 pt-1">( {{ shipment.recipient_name }} )</p>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="py-16 text-center text-slate-500 text-sm">
      Data Surat Jalan tidak ditemukan.
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import api from '@/plugins/axios'
import { ArrowLeft, Printer, Loader2 } from '@lucide/vue'

const route = useRoute()
const loading = ref(true)
const shipment = ref<{
  shipment_number: string
  tracking_code: string
  CreatedAt: string
  recipient_name: string
  recipient_phone?: string
  destination_address?: string
  courier_name?: string
  driver_name?: string
  vehicle_number?: string
  notes?: string
  invoice?: { invoice_number: string }
  items: Array<{
    ID: number
    quantity_sent: number
    quantity_returned: number
    notes?: string
    product?: { sku: string; name: string }
  }>
} | null>(null)
const company = ref<Record<string, any>>({})

const trackingUrl = computed(() => {
  if (!shipment.value) return ''
  return `${window.location.origin}/track/${encodeURIComponent(shipment.value.tracking_code)}`
})

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'long',
    year: 'numeric'
  }).format(new Date(raw))
}

const doPrint = () => {
  window.print()
}

onMounted(async () => {
  try {
    const [shpRes, compRes] = await Promise.all([
      api.get(`/api/shipments/${route.params.id}`),
      api.get('/api/settings/company')
    ])
    shipment.value = shpRes.data
    company.value = compRes.data || {}
  } finally {
    loading.value = false
  }
})
</script>
