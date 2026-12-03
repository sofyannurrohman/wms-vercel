<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Pengiriman &amp; Tracking</h2>
        <p class="text-slate-500 text-sm mt-1">
          Kelola barang keluar (Surat Jalan), tracking perjalanan pengiriman, dan barang masuk kembali (retur).
        </p>
      </div>
      <button
        @click="openCreateModal"
        class="inline-flex items-center gap-2 px-4 py-2.5 bg-gradient-to-r from-rose-700 to-red-800 hover:from-rose-600 hover:to-red-700 text-white text-sm font-semibold rounded-xl shadow-md shadow-rose-900/15 transition-all cursor-pointer"
      >
        <Plus class="w-4 h-4" />
        <span>Buat Pengiriman (Barang Keluar)</span>
      </button>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-amber-50 border border-amber-100 flex items-center justify-center shrink-0">
          <Package class="w-5 h-5 text-amber-600" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Disiapkan</p>
          <p class="text-xl font-bold text-slate-900 mt-0.5">{{ summary.preparing }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center shrink-0">
          <Truck class="w-5 h-5 text-blue-600" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Dalam Pengiriman</p>
          <p class="text-xl font-bold text-blue-700 mt-0.5">{{ summary.in_transit }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-emerald-50 border border-emerald-100 flex items-center justify-center shrink-0">
          <CheckCircle2 class="w-5 h-5 text-emerald-600" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Terkirim</p>
          <p class="text-xl font-bold text-emerald-700 mt-0.5">{{ summary.delivered }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-rose-50 border border-rose-100 flex items-center justify-center shrink-0">
          <Undo2 class="w-5 h-5 text-rose-600" />
        </div>
        <div class="min-w-0">
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Barang Kembali</p>
          <p class="text-xl font-bold text-rose-700 mt-0.5">{{ summary.partial_return + summary.returned }}</p>
        </div>
      </div>
    </div>

    <!-- Filter & Search Bar -->
    <div class="bg-white rounded-xl border border-slate-200 shadow-sm p-4 space-y-3">
      <div class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center">
        <div class="relative flex-1">
          <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            v-model="searchQuery"
            @input="debouncedFetch"
            type="text"
            placeholder="Cari No. Surat Jalan, No. Resi, nama penerima, atau kurir..."
            class="pl-9 pr-3 py-2 w-full border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 focus:border-transparent outline-none"
          />
        </div>
        <button
          @click="fetchShipments"
          class="inline-flex items-center justify-center gap-1.5 px-3.5 py-2 border border-slate-300 text-slate-700 hover:bg-slate-50 rounded-lg text-sm font-medium transition-colors cursor-pointer"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': loading }" />
          <span>Muat Ulang</span>
        </button>
      </div>

      <div class="flex flex-wrap gap-1.5">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          @click="selectStatusTab(tab.value)"
          class="px-3 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer border"
          :class="
            activeStatus === tab.value
              ? 'bg-rose-700 text-white border-rose-700 shadow-sm'
              : 'bg-slate-50 text-slate-600 border-slate-200 hover:bg-slate-100'
          "
        >
          {{ tab.label }}
        </button>
      </div>
    </div>

    <!-- Shipments Table -->
    <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200">
          <thead class="bg-slate-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Surat Jalan &amp; Resi</th>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Penerima &amp; Tujuan</th>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Kurir / Armada</th>
              <th class="px-4 py-3 text-center text-xs font-semibold text-slate-500 uppercase tracking-wider">Barang (Kirim / Kembali)</th>
              <th class="px-4 py-3 text-center text-xs font-semibold text-slate-500 uppercase tracking-wider">Status</th>
              <th class="px-4 py-3 text-right text-xs font-semibold text-slate-500 uppercase tracking-wider">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 bg-white">
            <tr v-if="loading">
              <td colspan="6" class="px-4 py-12 text-center text-slate-400 text-sm">
                <Loader2 class="w-7 h-7 animate-spin mx-auto mb-2 text-rose-600" />
                Memuat data pengiriman...
              </td>
            </tr>
            <tr v-else-if="shipments.length === 0">
              <td colspan="6" class="px-4 py-12 text-center text-slate-500 text-sm">
                Belum ada data pengiriman yang sesuai filter.
              </td>
            </tr>
            <tr
              v-else
              v-for="shp in shipments"
              :key="shp.ID"
              class="hover:bg-slate-50/80 transition-colors"
            >
              <td class="px-4 py-3.5 align-top">
                <div class="font-bold text-sm text-slate-900 font-mono">{{ shp.shipment_number }}</div>
                <div class="flex items-center gap-1.5 mt-1">
                  <span class="text-xs font-mono text-indigo-700 bg-indigo-50 px-2 py-0.5 rounded border border-indigo-100">
                    {{ shp.tracking_code }}
                  </span>
                  <button
                    @click="copyTrackingLink(shp.tracking_code)"
                    class="p-1 text-slate-400 hover:text-indigo-600 rounded transition-colors cursor-pointer"
                    title="Salin Link Tracking Publik"
                  >
                    <Copy class="w-3.5 h-3.5" />
                  </button>
                </div>
                <div class="text-[11px] text-slate-400 mt-1">
                  {{ formatDateTime(shp.CreatedAt) }}
                  <span v-if="shp.invoice" class="ml-1 text-emerald-700 font-medium">• {{ shp.invoice.invoice_number }}</span>
                  <span v-else-if="shp.deduct_stock" class="ml-1 text-rose-700 font-medium">• Potong Stok</span>
                </div>
              </td>

              <td class="px-4 py-3.5 align-top max-w-xs">
                <div class="text-sm font-semibold text-slate-800">{{ shp.recipient_name }}</div>
                <div v-if="shp.recipient_phone" class="text-xs text-slate-500">{{ shp.recipient_phone }}</div>
                <div class="text-xs text-slate-500 mt-0.5 line-clamp-2">{{ shp.destination_address || '-' }}</div>
              </td>

              <td class="px-4 py-3.5 align-top">
                <div class="text-sm font-medium text-slate-800">{{ shp.courier_name || 'Armada Internal' }}</div>
                <div v-if="shp.driver_name || shp.vehicle_number" class="text-xs text-slate-500 mt-0.5">
                  {{ [shp.driver_name, shp.vehicle_number].filter(Boolean).join(' • ') }}
                </div>
                <div v-if="latestLocation(shp)" class="text-[11px] text-slate-500 mt-1 flex items-center gap-1">
                  <MapPin class="w-3 h-3 text-rose-500 shrink-0" />
                  <span class="truncate max-w-[170px]">{{ latestLocation(shp) }}</span>
                </div>
              </td>

              <td class="px-4 py-3.5 align-top text-center">
                <div class="inline-flex items-center gap-1.5 text-xs font-bold flex-wrap justify-center">
                  <span class="px-2 py-0.5 rounded-md bg-slate-100 text-slate-700">
                    Keluar: {{ totalSent(shp) }}
                  </span>
                  <span
                    v-if="totalInvoiced(shp) > 0"
                    class="px-2 py-0.5 rounded-md bg-emerald-100 text-emerald-700"
                  >
                    Faktur: {{ totalInvoiced(shp) }}
                  </span>
                  <span
                    v-if="totalReturned(shp) > 0"
                    class="px-2 py-0.5 rounded-md bg-rose-100 text-rose-700"
                  >
                    Kembali: {{ totalReturned(shp) }}
                  </span>
                </div>
                <div class="text-[11px] text-slate-400 mt-1">
                  {{ shp.items?.length || 0 }} produk
                  <span v-if="shp.deduct_stock && totalRemaining(shp) > 0" class="text-blue-600 font-semibold">
                    • Sisa di armada: {{ totalRemaining(shp) }}
                  </span>
                </div>
              </td>

              <td class="px-4 py-3.5 align-top text-center whitespace-nowrap">
                <span
                  class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-bold border"
                  :class="statusBadgeClass(shp.status)"
                >
                  {{ statusLabel(shp.status) }}
                </span>
              </td>

              <td class="px-4 py-3.5 align-top text-right whitespace-nowrap">
                <div class="flex items-center justify-end gap-1.5 flex-wrap">
                  <button
                    @click="openDetailModal(shp.ID)"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-blue-50 text-blue-700 hover:bg-blue-100 border border-blue-200 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
                    title="Lihat & Update Tracking"
                  >
                    <MapPin class="w-3.5 h-3.5" />
                    <span>Tracking</span>
                  </button>

                  <button
                    v-if="canCreateInvoice(shp)"
                    @click="openInvoiceModal(shp.ID)"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 border border-emerald-200 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
                    title="Buat Faktur dari Barang Armada Keliling"
                  >
                    <Receipt class="w-3.5 h-3.5" />
                    <span>Faktur</span>
                  </button>

                  <button
                    v-if="canRecordReturn(shp)"
                    @click="openReturnModal(shp.ID)"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-amber-50 text-amber-800 hover:bg-amber-100 border border-amber-200 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
                    title="Catat Barang Masuk Kembali (Retur)"
                  >
                    <Undo2 class="w-3.5 h-3.5" />
                    <span>Kembali</span>
                  </button>

                  <router-link
                    :to="`/print/shipment/${shp.ID}`"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-slate-100 text-slate-700 hover:bg-slate-200 border border-slate-200 rounded-lg text-xs font-semibold transition-colors"
                    title="Cetak Surat Jalan"
                  >
                    <Printer class="w-3.5 h-3.5" />
                  </router-link>

                  <button
                    v-if="shp.status === 'PREPARING'"
                    @click="confirmCancel(shp)"
                    class="inline-flex items-center gap-1 px-2 py-1.5 bg-red-50 text-red-700 hover:bg-red-100 border border-red-200 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
                    title="Batalkan Pengiriman"
                  >
                    <X class="w-3.5 h-3.5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL 1: BUAT PENGIRIMAN (BARANG KELUAR)                               -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showCreateModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-3xl max-h-[92vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <div>
            <h3 class="text-lg font-bold text-slate-900">Buat Pengiriman Baru (Barang Keluar)</h3>
            <p class="text-xs text-slate-500 mt-0.5">Catat Surat Jalan dan nomor tracking pengiriman barang.</p>
          </div>
          <button @click="showCreateModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="submitCreateShipment" class="p-6 overflow-y-auto space-y-5 flex-1">
          <!-- Mode Pengiriman -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <button
              type="button"
              @click="setCreateMode('standalone')"
              class="p-3.5 rounded-xl border text-left transition-all cursor-pointer"
              :class="
                createMode === 'standalone'
                  ? 'border-rose-600 bg-rose-50/70 ring-2 ring-rose-500/20'
                  : 'border-slate-200 hover:bg-slate-50'
              "
            >
              <div class="text-sm font-bold text-slate-900">Sales Keliling / Barang Keluar</div>
              <p class="text-xs text-slate-500 mt-0.5">Tanpa faktur awal. Otomatis memotong stok gudang saat keluar.</p>
            </button>

            <button
              type="button"
              @click="setCreateMode('invoice')"
              class="p-3.5 rounded-xl border text-left transition-all cursor-pointer"
              :class="
                createMode === 'invoice'
                  ? 'border-rose-600 bg-rose-50/70 ring-2 ring-rose-500/20'
                  : 'border-slate-200 hover:bg-slate-50'
              "
            >
              <div class="text-sm font-bold text-slate-900">Dari Faktur Penjualan</div>
              <p class="text-xs text-slate-500 mt-0.5">Ambil item dari faktur tanpa memotong stok dua kali.</p>
            </button>
          </div>

          <!-- Pilih Faktur jika mode invoice -->
          <div v-if="createMode === 'invoice'" class="bg-emerald-50/70 border border-emerald-200 rounded-xl p-4 space-y-2">
            <label class="block text-xs font-bold text-emerald-900 uppercase tracking-wide">Pilih Faktur Referensi</label>
            <select
              v-model="selectedInvoiceId"
              @change="onSelectInvoice"
              class="w-full px-3 py-2 border border-emerald-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-emerald-500 outline-none"
            >
              <option :value="0">-- Pilih Faktur Penjualan --</option>
              <option v-for="inv in invoices" :key="inv.ID" :value="inv.ID">
                {{ inv.invoice_number }} — {{ inv.partner?.name || 'Pelanggan Umum' }} ({{ inv.status }})
              </option>
            </select>
            <p class="text-[11px] text-emerald-800">
              Stok tidak akan dipotong ulang karena sudah terpotong saat faktur dibuat.
            </p>
          </div>

          <!-- Info Penerima -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Mitra / Pelanggan (Opsional)</label>
              <select
                v-model="createForm.partner_id"
                @change="onSelectPartner"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
              >
                <option :value="0">-- Isi Manual / Bukan Mitra Terdaftar --</option>
                <option v-for="p in partners" :key="p.ID" :value="p.ID">
                  {{ p.name }} ({{ p.type }})
                </option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Nama Penerima / Sales (Opsional)</label>
              <input
                v-model="createForm.recipient_name"
                type="text"
                placeholder="Kosongkan untuk 'Sales Keliling / Kanvas'"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">No. Telepon Penerima</label>
              <input
                v-model="createForm.recipient_phone"
                type="text"
                placeholder="08xxxxxxxxxx"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Status Awal</label>
              <select
                v-model="createForm.initial_status"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
              >
                <option value="PREPARING">Disiapkan (Packing di Gudang)</option>
                <option value="IN_TRANSIT">Langsung Dikirim (Dalam Perjalanan)</option>
              </select>
            </div>

            <div class="sm:col-span-2">
              <label class="block text-xs font-semibold text-slate-700 mb-1">Alamat Tujuan Pengiriman</label>
              <textarea
                v-model="createForm.destination_address"
                rows="2"
                placeholder="Alamat lengkap tujuan pengiriman..."
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              ></textarea>
            </div>
          </div>

          <!-- Info Kurir & Tracking -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
            <div class="sm:col-span-2">
              <label class="block text-xs font-semibold text-slate-700 mb-1">Pilih Kendaraan Armada (Opsional)</label>
              <select
                v-model="createForm.vehicle_id"
                @change="onSelectVehicle"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
              >
                <option :value="0">-- Ekspedisi Luar / Isi Manual --</option>
                <option v-for="v in vehicles" :key="v.ID" :value="v.ID">
                  {{ v.plate_number }} — {{ v.name }} ({{ v.type }}) {{ v.default_driver ? `• Sopir: ${v.default_driver}` : '' }} [{{ v.status === 'AVAILABLE' ? 'Tersedia' : v.status }}]
                </option>
              </select>
              <p class="text-[11px] text-slate-400 mt-1">
                Memilih armada otomatis mengubah status kendaraan menjadi <strong>Sedang Mengirim</strong> saat berangkat.
              </p>
            </div>

            <div class="sm:col-span-2">
              <button
                type="button"
                @click="showCreateOptional = !showCreateOptional"
                class="text-xs font-semibold text-slate-600 hover:text-slate-900 flex items-center gap-1.5 cursor-pointer"
              >
                <span>{{ showCreateOptional ? '▾' : '▸' }} Detail Tambahan (Kurir / Resi / Sopir / Estimasi)</span>
              </button>
            </div>

            <template v-if="showCreateOptional">
              <div>
                <label class="block text-xs font-semibold text-slate-700 mb-1">Kurir / Ekspedisi</label>
                <input
                  v-model="createForm.courier_name"
                  type="text"
                  placeholder="Contoh: Armada Internal, JNE Cargo"
                  class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
                />
              </div>

              <div>
                <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor Resi / Kode Tracking (Opsional)</label>
                <input
                  v-model="createForm.tracking_code"
                  type="text"
                  placeholder="Kosongkan untuk generate otomatis (TRK-...)"
                  class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm font-mono focus:ring-2 focus:ring-rose-500 outline-none"
                />
              </div>

              <div>
                <label class="block text-xs font-semibold text-slate-700 mb-1">Nama Sopir / Sales</label>
                <input
                  v-model="createForm.driver_name"
                  type="text"
                  placeholder="Opsional"
                  class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
                />
              </div>

              <div>
                <label class="block text-xs font-semibold text-slate-700 mb-1">Plat Kendaraan &amp; Estimasi Tiba</label>
                <div class="grid grid-cols-2 gap-2">
                  <input
                    v-model="createForm.vehicle_number"
                    type="text"
                    placeholder="L 1234 AB"
                    class="px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
                  />
                  <input
                    v-model="createForm.estimated_arrival"
                    type="date"
                    class="px-2.5 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
                  />
                </div>
              </div>
            </template>
          </div>

          <!-- Daftar Barang Keluar -->
          <div class="pt-2 border-t border-slate-100 space-y-3">
            <div class="flex items-center justify-between">
              <label class="text-xs font-bold text-slate-700 uppercase tracking-wide">Daftar Barang Dikirim</label>
              <button
                type="button"
                @click="addCreateItem"
                class="inline-flex items-center gap-1 text-xs font-semibold text-rose-700 hover:text-rose-800 cursor-pointer"
              >
                <Plus class="w-3.5 h-3.5" />
                <span>Tambah Barang</span>
              </button>
            </div>

            <div
              v-for="(item, idx) in createForm.items"
              :key="idx"
              class="grid grid-cols-12 gap-2 items-center bg-slate-50 p-3 rounded-xl border border-slate-200"
            >
              <div class="col-span-12 sm:col-span-6">
                <select
                  v-model="item.product_id"
                  required
                  class="w-full px-2.5 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
                >
                  <option :value="0" disabled>-- Pilih Produk --</option>
                  <option v-for="prod in products" :key="prod.ID" :value="prod.ID">
                    {{ prod.sku }} — {{ prod.name }} (Stok: {{ prod.current_stock }})
                  </option>
                </select>
              </div>
              <div class="col-span-5 sm:col-span-2">
                <input
                  v-model.number="item.quantity_sent"
                  type="number"
                  min="1"
                  required
                  placeholder="Qty"
                  class="w-full px-2.5 py-2 border border-slate-300 rounded-lg text-sm text-center font-semibold focus:ring-2 focus:ring-rose-500 outline-none"
                />
              </div>
              <div class="col-span-6 sm:col-span-3">
                <input
                  v-model="item.notes"
                  type="text"
                  placeholder="Ket. item"
                  class="w-full px-2.5 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
                />
              </div>
              <div class="col-span-1 text-right">
                <button
                  type="button"
                  v-if="createForm.items.length > 1"
                  @click="removeCreateItem(idx)"
                  class="p-1.5 text-red-500 hover:bg-red-50 rounded-lg cursor-pointer"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1">Catatan Tambahan</label>
            <input
              v-model="createForm.notes"
              type="text"
              placeholder="Catatan pengiriman / instruksi bongkar muat..."
              class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
            />
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-slate-100">
            <button
              type="button"
              @click="showCreateModal = false"
              class="px-4 py-2 text-sm font-semibold text-slate-600 bg-slate-100 hover:bg-slate-200 rounded-lg cursor-pointer"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="submitting"
              class="inline-flex items-center gap-2 px-5 py-2 text-sm font-semibold text-white bg-rose-700 hover:bg-rose-800 rounded-lg disabled:opacity-60 cursor-pointer"
            >
              <Loader2 v-if="submitting" class="w-4 h-4 animate-spin" />
              <span>Simpan &amp; Buat Surat Jalan</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL 2: DETAIL & TRACKING PENGIRIMAN                                  -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showDetailModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-4xl max-h-[92vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <div>
            <div class="flex items-center gap-2.5 flex-wrap">
              <h3 class="text-lg font-bold text-slate-900 font-mono">{{ selectedShipment?.shipment_number }}</h3>
              <span
                v-if="selectedShipment"
                class="px-2.5 py-0.5 rounded-full text-xs font-bold border"
                :class="statusBadgeClass(selectedShipment.status)"
              >
                {{ statusLabel(selectedShipment.status) }}
              </span>
            </div>
            <p v-if="selectedShipment" class="text-xs text-slate-500 mt-1">
              Resi: <span class="font-mono font-semibold text-indigo-700">{{ selectedShipment.tracking_code }}</span>
              • Penerima: <span class="font-semibold text-slate-700">{{ selectedShipment.recipient_name }}</span>
            </p>
          </div>
          <button @click="showDetailModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div v-if="detailLoading" class="p-12 text-center text-slate-400">
          <Loader2 class="w-8 h-8 animate-spin mx-auto mb-2 text-rose-600" />
          Memuat detail pengiriman...
        </div>

        <div v-else-if="selectedShipment" class="p-6 overflow-y-auto space-y-6 flex-1">
          <!-- Quick Actions Bar -->
          <div class="flex flex-wrap gap-2">
            <button
              @click="copyTrackingLink(selectedShipment.tracking_code)"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-indigo-50 text-indigo-700 hover:bg-indigo-100 border border-indigo-200 rounded-lg text-xs font-semibold cursor-pointer"
            >
              <Copy class="w-3.5 h-3.5" />
              <span>Salin Link Tracking Publik</span>
            </button>
            <a
              :href="`/track/${encodeURIComponent(selectedShipment.tracking_code)}`"
              target="_blank"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-slate-100 text-slate-700 hover:bg-slate-200 border border-slate-200 rounded-lg text-xs font-semibold"
            >
              <ExternalLink class="w-3.5 h-3.5" />
              <span>Buka Halaman Tracking</span>
            </a>
            <router-link
              :to="`/print/shipment/${selectedShipment.ID}`"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-slate-100 text-slate-700 hover:bg-slate-200 border border-slate-200 rounded-lg text-xs font-semibold"
            >
              <Printer class="w-3.5 h-3.5" />
              <span>Cetak Surat Jalan</span>
            </router-link>
            <button
              v-if="canRecordReturn(selectedShipment)"
              @click="switchToReturnFromDetail"
              class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-amber-50 text-amber-800 hover:bg-amber-100 border border-amber-200 rounded-lg text-xs font-semibold cursor-pointer"
            >
              <Undo2 class="w-3.5 h-3.5" />
              <span>Catat Barang Masuk Kembali</span>
            </button>
          </div>

          <!-- Ringkasan Pengiriman & Item -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 bg-slate-50 rounded-xl p-4 border border-slate-200 text-xs">
            <div class="space-y-1">
              <p class="text-slate-400 uppercase font-bold text-[10px]">Tujuan Pengiriman</p>
              <p class="font-bold text-slate-800 text-sm">{{ selectedShipment.recipient_name }}</p>
              <p v-if="selectedShipment.recipient_phone" class="text-slate-600">Telp: {{ selectedShipment.recipient_phone }}</p>
              <p class="text-slate-600">{{ selectedShipment.destination_address || '-' }}</p>
            </div>
            <div class="space-y-1">
              <p class="text-slate-400 uppercase font-bold text-[10px]">Kurir &amp; Armada</p>
              <p class="font-bold text-slate-800 text-sm">{{ selectedShipment.courier_name || 'Armada Internal' }}</p>
              <p v-if="selectedShipment.driver_name" class="text-slate-600">Sopir: {{ selectedShipment.driver_name }}</p>
              <p v-if="selectedShipment.vehicle_number" class="text-slate-600">No. Pol: {{ selectedShipment.vehicle_number }}</p>
              <p v-if="selectedShipment.estimated_arrival" class="text-slate-600">
                Estimasi Tiba: {{ formatDateOnly(selectedShipment.estimated_arrival) }}
              </p>
            </div>
          </div>

          <!-- Tabel Item -->
          <div>
            <h4 class="text-xs font-bold text-slate-600 uppercase tracking-wider mb-2">Daftar Barang</h4>
            <div class="border border-slate-200 rounded-xl overflow-hidden">
              <table class="min-w-full divide-y divide-slate-200 text-sm">
                <thead class="bg-slate-50 text-xs text-slate-500">
                  <tr>
                    <th class="px-3 py-2 text-left">Produk</th>
                    <th class="px-3 py-2 text-center">Dikirim</th>
                    <th class="px-3 py-2 text-center">Terjual (Faktur)</th>
                    <th class="px-3 py-2 text-center">Masuk Kembali</th>
                    <th class="px-3 py-2 text-center">Sisa di Armada</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 bg-white">
                  <tr v-for="item in selectedShipment.items" :key="item.ID">
                    <td class="px-3 py-2">
                      <div class="font-semibold text-slate-800">{{ item.product?.name }}</div>
                      <div class="text-xs font-mono text-slate-400">{{ item.product?.sku }}</div>
                    </td>
                    <td class="px-3 py-2 text-center font-semibold text-slate-700">{{ item.quantity_sent }}</td>
                    <td class="px-3 py-2 text-center font-semibold" :class="(item.quantity_invoiced || 0) > 0 ? 'text-emerald-600' : 'text-slate-400'">
                      {{ item.quantity_invoiced || 0 }}
                    </td>
                    <td class="px-3 py-2 text-center font-semibold" :class="item.quantity_returned > 0 ? 'text-rose-600' : 'text-slate-400'">
                      {{ item.quantity_returned }}
                    </td>
                    <td class="px-3 py-2 text-center font-bold text-blue-700">
                      {{ Math.max(0, item.quantity_sent - (item.quantity_invoiced || 0) - item.quantity_returned) }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Form Update Tracking -->
          <div
            v-if="selectedShipment.status !== 'CANCELLED' && selectedShipment.status !== 'RETURNED'"
            class="bg-blue-50/60 border border-blue-200 rounded-xl p-4 space-y-3"
          >
            <h4 class="text-sm font-bold text-blue-950 flex items-center gap-2">
              <MapPin class="w-4 h-4 text-blue-600" />
              <span>Tambah Update Tracking Pengiriman</span>
            </h4>
            <form @submit.prevent="submitTrackingUpdate" class="space-y-3">
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Status</label>
                  <select
                    v-model="trackingForm.status"
                    class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-blue-500 outline-none"
                  >
                    <option v-if="selectedShipment.status === 'PREPARING'" value="PREPARING">Disiapkan (Update Lokasi)</option>
                    <option v-if="['PREPARING', 'IN_TRANSIT'].includes(selectedShipment.status)" value="IN_TRANSIT">Dalam Pengiriman</option>
                    <option value="DELIVERED">Terkirim / Diterima</option>
                  </select>
                </div>
                <div class="sm:col-span-2">
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Lokasi Saat Ini</label>
                  <input
                    v-model="trackingForm.location"
                    type="text"
                    placeholder="Contoh: Gudang Surabaya / Hub Sidoarjo / Alamat Penerima"
                    class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-blue-500 outline-none"
                  />
                </div>
              </div>

              <div>
                <label class="block text-xs font-semibold text-slate-700 mb-1">Keterangan / Aktivitas</label>
                <input
                  v-model="trackingForm.description"
                  type="text"
                  placeholder="Contoh: Paket dibawa sopir Budi menuju tujuan / Diterima oleh Ibu Ani"
                  class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-blue-500 outline-none"
                />
              </div>

              <!-- Upload Foto Bukti -->
              <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-1">
                <div class="flex items-center gap-3">
                  <label class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-white hover:bg-slate-50 border border-slate-300 rounded-lg text-xs font-semibold text-slate-700 cursor-pointer">
                    <Camera class="w-4 h-4 text-blue-600" />
                    <span>{{ uploadingProof ? 'Mengunggah...' : 'Lampirkan Foto Bukti (<2MB)' }}</span>
                    <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" @change="handleProofUpload" :disabled="uploadingProof" />
                  </label>
                  <a
                    v-if="trackingForm.proof_image_url"
                    :href="resolveImageUrl(trackingForm.proof_image_url)"
                    target="_blank"
                    class="text-xs font-semibold text-emerald-700 underline"
                  >
                    Foto terlampir ✓
                  </a>
                </div>

                <button
                  type="submit"
                  :disabled="submittingTracking || uploadingProof"
                  class="inline-flex items-center justify-center gap-1.5 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white text-xs font-bold rounded-lg disabled:opacity-60 cursor-pointer"
                >
                  <Loader2 v-if="submittingTracking" class="w-3.5 h-3.5 animate-spin" />
                  <span>Simpan Update Tracking</span>
                </button>
              </div>
            </form>
          </div>

          <!-- Timeline Tracking -->
          <div>
            <h4 class="text-xs font-bold text-slate-600 uppercase tracking-wider mb-3">Riwayat Tracking Pengiriman</h4>
            <div class="space-y-4 border-l-2 border-slate-200 pl-4 ml-2">
              <div v-for="log in selectedShipment.tracking_logs" :key="log.ID" class="relative">
                <span
                  class="w-3 h-3 rounded-full absolute -left-[23px] top-1.5 ring-4 ring-white"
                  :class="statusDotClass(log.status)"
                ></span>
                <div class="bg-white border border-slate-200 rounded-xl p-3.5 shadow-sm">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex items-center gap-2">
                      <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase border" :class="statusBadgeClass(log.status)">
                        {{ statusLabel(log.status) }}
                      </span>
                      <span v-if="log.location" class="text-xs font-semibold text-slate-700 flex items-center gap-1">
                        <MapPin class="w-3 h-3 text-rose-500" />
                        {{ log.location }}
                      </span>
                    </div>
                    <span class="text-[11px] text-slate-400">{{ formatDateTime(log.CreatedAt) }}</span>
                  </div>
                  <p class="text-sm text-slate-700 mt-1.5">{{ log.description }}</p>
                  <div v-if="log.proof_image_url" class="mt-2.5">
                    <a :href="resolveImageUrl(log.proof_image_url)" target="_blank" class="inline-block">
                      <img
                        :src="resolveImageUrl(log.proof_image_url)"
                        alt="Bukti Pengiriman"
                        class="h-28 w-auto rounded-lg border border-slate-200 object-cover hover:opacity-90 transition-opacity"
                      />
                    </a>
                  </div>
                  <div class="text-[11px] text-slate-400 mt-1.5">Dicatat oleh: {{ log.recorded_by || 'system' }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Riwayat Barang Masuk Kembali -->
          <div v-if="selectedShipment.return_logs && selectedShipment.return_logs.length > 0">
            <h4 class="text-xs font-bold text-rose-700 uppercase tracking-wider mb-2">Riwayat Barang Masuk Kembali</h4>
            <div class="space-y-2">
              <div
                v-for="rlog in selectedShipment.return_logs"
                :key="rlog.ID"
                class="bg-rose-50/60 border border-rose-200 rounded-xl p-3 flex flex-wrap items-center justify-between gap-2 text-xs"
              >
                <div>
                  <span class="font-bold text-slate-800">{{ rlog.product?.name }}</span>
                  <span class="ml-2 font-bold text-rose-700">+{{ rlog.quantity }} unit</span>
                  <span
                    class="ml-2 px-2 py-0.5 rounded font-semibold"
                    :class="rlog.condition === 'GOOD' ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'"
                  >
                    {{ rlog.condition === 'GOOD' ? 'Baik' : 'Rusak' }}
                  </span>
                  <span class="ml-2 text-slate-500">
                    ({{ rlog.restocked ? 'Masuk stok gudang' : 'Tidak masuk stok jual' }})
                  </span>
                  <p v-if="rlog.reason" class="text-slate-600 mt-1">Alasan: {{ rlog.reason }}</p>
                </div>
                <span class="text-slate-400">{{ formatDateTime(rlog.CreatedAt) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL 3: BARANG MASUK KEMBALI (RETUR PENGIRIMAN)                       -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showReturnModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-2xl max-h-[90vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <div>
            <h3 class="text-lg font-bold text-slate-900">Barang Masuk Kembali (Retur Pengiriman)</h3>
            <p v-if="returnTarget" class="text-xs text-slate-500 mt-0.5">
              {{ returnTarget.shipment_number }} — {{ returnTarget.recipient_name }}
            </p>
          </div>
          <button @click="showReturnModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form v-if="returnTarget" @submit.prevent="submitReturnItems" class="p-6 overflow-y-auto space-y-4 flex-1">
          <div class="bg-amber-50 border border-amber-200 rounded-xl p-3 text-xs text-amber-900">
            Barang yang kembali dalam kondisi <strong>Baik (GOOD)</strong> otomatis menambah stok gudang &amp; tercatat di Kartu Stok. Barang <strong>Rusak (DAMAGED)</strong> dicatat di log tanpa menambah stok layak jual.
          </div>

          <div class="space-y-3">
            <div
              v-for="row in returnForm.items"
              :key="row.shipment_item_id"
              class="bg-slate-50 border border-slate-200 rounded-xl p-3.5 space-y-2.5"
            >
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div class="text-sm font-bold text-slate-800">{{ row.product_name }}</div>
                  <div class="text-xs text-slate-500">
                    Dikirim: {{ row.quantity_sent }} • Sudah kembali: {{ row.quantity_returned }} • Sisa: <strong>{{ row.max_return }}</strong>
                  </div>
                </div>
                <div class="w-28">
                  <label class="block text-[10px] font-bold text-slate-500 uppercase mb-0.5">Qty Kembali</label>
                  <input
                    v-model.number="row.quantity"
                    type="number"
                    min="0"
                    :max="row.max_return"
                    class="w-full px-2.5 py-1.5 border border-slate-300 rounded-lg text-sm font-bold text-center bg-white focus:ring-2 focus:ring-amber-500 outline-none"
                  />
                </div>
              </div>

              <div v-if="row.quantity > 0" class="grid grid-cols-1 sm:grid-cols-2 gap-2 pt-2 border-t border-slate-200">
                <div>
                  <label class="block text-[11px] font-semibold text-slate-600 mb-1">Kondisi Barang</label>
                  <select
                    v-model="row.condition"
                    class="w-full px-2.5 py-1.5 border border-slate-300 rounded-lg text-xs bg-white focus:ring-2 focus:ring-amber-500 outline-none"
                  >
                    <option value="GOOD">Baik (Masuk Stok Gudang)</option>
                    <option value="DAMAGED">Rusak (Tidak Masuk Stok Jual)</option>
                  </select>
                </div>
                <div>
                  <label class="block text-[11px] font-semibold text-slate-600 mb-1">Alasan Pengembalian</label>
                  <input
                    v-model="row.reason"
                    type="text"
                    placeholder="Contoh: Kelebihan kirim / Batal sebagian / Kemasan rusak"
                    class="w-full px-2.5 py-1.5 border border-slate-300 rounded-lg text-xs bg-white focus:ring-2 focus:ring-amber-500 outline-none"
                  />
                </div>
              </div>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-slate-100">
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Lokasi Penerimaan Gudang</label>
              <input
                v-model="returnForm.location"
                type="text"
                placeholder="Gudang Utama"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-amber-500 outline-none"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Catatan Umum</label>
              <input
                v-model="returnForm.notes"
                type="text"
                placeholder="Opsional..."
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-amber-500 outline-none"
              />
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-slate-100">
            <button
              type="button"
              @click="showReturnModal = false"
              class="px-4 py-2 text-sm font-semibold text-slate-600 bg-slate-100 hover:bg-slate-200 rounded-lg cursor-pointer"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="submittingReturn"
              class="inline-flex items-center gap-2 px-5 py-2 text-sm font-semibold text-white bg-amber-600 hover:bg-amber-700 rounded-lg disabled:opacity-60 cursor-pointer"
            >
              <Loader2 v-if="submittingReturn" class="w-4 h-4 animate-spin" />
              <span>Simpan Barang Masuk Kembali</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL 4: BUAT FAKTUR DARI ARMADA KELILING                               -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showInvoiceModal && invoiceTarget" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-3xl max-h-[92vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between bg-emerald-50/70">
          <div>
            <h3 class="text-lg font-bold text-slate-900">Buat Faktur dari Armada Keliling</h3>
            <p class="text-xs text-slate-600 mt-0.5">
              {{ invoiceTarget.shipment_number }} • Stok gudang tidak dipotong ulang (sudah terpotong saat berangkat).
            </p>
          </div>
          <button @click="showInvoiceModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="submitCreateInvoice" class="p-6 overflow-y-auto space-y-4 flex-1">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Pelanggan / Pembeli</label>
              <select
                v-model="invoiceForm.partner_id"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-emerald-500 outline-none"
              >
                <option :value="0">Pelanggan Umum</option>
                <option v-for="p in partners" :key="p.ID" :value="p.ID">
                  {{ p.name }} ({{ p.type }})
                </option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Status Pembayaran</label>
              <select
                v-model="invoiceForm.status"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-emerald-500 outline-none"
              >
                <option value="UNPAID">Belum Lunas (UNPAID)</option>
                <option value="PAID">Lunas (PAID)</option>
              </select>
            </div>
          </div>

          <div class="space-y-2.5">
            <label class="block text-xs font-semibold text-slate-700">Pilih Barang Terjual dari Armada</label>
            <div v-for="item in invoiceForm.items" :key="item.shipment_item_id" class="p-3 border border-slate-200 rounded-xl bg-slate-50/70 space-y-2">
              <div class="flex items-center justify-between gap-2">
                <div class="text-sm font-bold text-slate-800">{{ item.product_name }}</div>
                <span class="text-xs font-semibold text-blue-700 bg-blue-50 px-2 py-0.5 rounded">
                  Sisa di armada: {{ item.max_qty }}
                </span>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="block text-[11px] font-semibold text-slate-600 mb-1">Jumlah Terjual</label>
                  <input
                    v-model.number="item.quantity"
                    type="number"
                    min="0"
                    :max="item.max_qty"
                    class="w-full px-3 py-1.5 border border-slate-300 rounded-lg text-sm bg-white font-semibold"
                  />
                </div>
                <div>
                  <label class="block text-[11px] font-semibold text-slate-600 mb-1">Harga Jual / Unit (Rp)</label>
                  <input
                    v-model.number="item.unit_price"
                    type="number"
                    min="0"
                    class="w-full px-3 py-1.5 border border-slate-300 rounded-lg text-sm bg-white font-semibold"
                  />
                </div>
              </div>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2 border-t border-slate-100">
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Diskon (Rp)</label>
              <input v-model.number="invoiceForm.discount" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Ongkos Kirim (Rp)</label>
              <input v-model.number="invoiceForm.shipping_cost" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div class="flex items-end pb-2">
              <label class="inline-flex items-center gap-2 text-xs font-semibold text-slate-700 cursor-pointer">
                <input v-model="invoiceForm.is_taxable" type="checkbox" class="rounded border-slate-300 text-emerald-600" />
                <span>Kenakan PPN</span>
              </label>
            </div>
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-700 mb-1">Catatan (Opsional)</label>
            <input
              v-model="invoiceForm.notes"
              type="text"
              placeholder="Contoh: Penjualan di Toko Berkah Jaya..."
              class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-emerald-500 outline-none"
            />
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-slate-100">
            <button
              type="button"
              @click="showInvoiceModal = false"
              class="px-4 py-2 text-sm font-semibold text-slate-600 bg-slate-100 hover:bg-slate-200 rounded-lg cursor-pointer"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="submittingInvoice"
              class="inline-flex items-center gap-2 px-5 py-2 text-sm font-semibold text-white bg-emerald-600 hover:bg-emerald-700 rounded-lg disabled:opacity-60 cursor-pointer"
            >
              <Loader2 v-if="submittingInvoice" class="w-4 h-4 animate-spin" />
              <span>Terbitkan Faktur</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import api from '@/plugins/axios'
import { notify } from '@/lib/notify'
import {
  Plus,
  Package,
  Truck,
  CheckCircle2,
  Undo2,
  Search,
  RefreshCw,
  MapPin,
  Copy,
  Printer,
  X,
  Loader2,
  Trash2,
  Camera,
  ExternalLink,
  Receipt
} from '@lucide/vue'

interface Product {
  ID: number
  sku: string
  name: string
  current_stock: number
  standard_price?: number
}

interface Partner {
  ID: number
  name: string
  type: string
  address?: string
}

interface VehicleOption {
  ID: number
  plate_number: string
  name: string
  type: string
  default_driver: string
  status: string
}

interface Invoice {
  ID: number
  invoice_number: string
  status: string
  partner_id: number
  partner?: Partner
  items?: Array<{
    product_id: number
    quantity: number
    product?: Product
  }>
}

interface ShipmentItem {
  ID: number
  product_id: number
  quantity_sent: number
  quantity_invoiced?: number
  quantity_returned: number
  notes: string
  product?: Product
}

interface ShipmentTrackingLog {
  ID: number
  status: string
  location: string
  description: string
  proof_image_url: string
  recorded_by: string
  CreatedAt: string
}

interface ShipmentReturnLog {
  ID: number
  product_id: number
  quantity: number
  condition: string
  restocked: boolean
  reason: string
  recorded_by: string
  CreatedAt: string
  product?: Product
}

interface Shipment {
  ID: number
  CreatedAt: string
  shipment_number: string
  tracking_code: string
  invoice_id?: number
  invoice?: Invoice
  partner_id?: number
  partner?: Partner
  recipient_name: string
  recipient_phone: string
  destination_address: string
  courier_name: string
  driver_name: string
  vehicle_number: string
  status: string
  deduct_stock: boolean
  shipped_at?: string
  estimated_arrival?: string
  delivered_at?: string
  notes: string
  items: ShipmentItem[]
  tracking_logs: ShipmentTrackingLog[]
  return_logs?: ShipmentReturnLog[]
}

const apiBase = import.meta.env.VITE_API_BASE_URL ?? (import.meta.env.DEV ? 'http://localhost:8080' : '')
const resolveImageUrl = (url?: string): string => {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:')) return url
  return `${apiBase}${url}`
}

const shipments = ref<Shipment[]>([])
const products = ref<Product[]>([])
const partners = ref<Partner[]>([])
const invoices = ref<Invoice[]>([])
const vehicles = ref<VehicleOption[]>([])
const loading = ref(false)
const searchQuery = ref('')
const activeStatus = ref('ALL')

const summary = ref({
  total: 0,
  preparing: 0,
  in_transit: 0,
  delivered: 0,
  partial_return: 0,
  returned: 0,
  cancelled: 0
})

const statusTabs = [
  { label: 'Semua', value: 'ALL' },
  { label: 'Disiapkan', value: 'PREPARING' },
  { label: 'Dalam Pengiriman', value: 'IN_TRANSIT' },
  { label: 'Terkirim', value: 'DELIVERED' },
  { label: 'Ada Barang Kembali', value: 'RETURN_ANY' },
  { label: 'Dibatalkan', value: 'CANCELLED' }
]

// Create Modal State
const showCreateModal = ref(false)
const showCreateOptional = ref(false)
const createMode = ref<'standalone' | 'invoice'>('standalone')
const selectedInvoiceId = ref<number>(0)
const submitting = ref(false)
const createForm = ref({
  partner_id: 0,
  vehicle_id: 0,
  recipient_name: '',
  recipient_phone: '',
  destination_address: '',
  courier_name: 'Armada Internal',
  driver_name: '',
  vehicle_number: '',
  tracking_code: '',
  initial_status: 'PREPARING',
  estimated_arrival: '',
  notes: '',
  items: [{ product_id: 0, quantity_sent: 1, notes: '' }]
})

// Detail & Tracking Modal State
const showDetailModal = ref(false)
const detailLoading = ref(false)
const selectedShipment = ref<Shipment | null>(null)
const submittingTracking = ref(false)
const uploadingProof = ref(false)
const trackingForm = ref({
  status: 'IN_TRANSIT',
  location: '',
  description: '',
  proof_image_url: ''
})

// Return Modal State
const showReturnModal = ref(false)
const returnTarget = ref<Shipment | null>(null)
const submittingReturn = ref(false)
const returnForm = ref({
  location: 'Gudang Utama',
  notes: '',
  items: [] as Array<{
    shipment_item_id: number
    product_name: string
    quantity_sent: number
    quantity_returned: number
    max_return: number
    quantity: number
    condition: 'GOOD' | 'DAMAGED'
    reason: string
  }>
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
const debouncedFetch = () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => fetchShipments(), 300)
}

const fetchShipments = async () => {
  loading.value = true
  try {
    const params: Record<string, string> = {}
    if (activeStatus.value !== 'ALL') params.status = activeStatus.value
    if (searchQuery.value.trim()) params.search = searchQuery.value.trim()
    const res = await api.get('/api/shipments', { params })
    shipments.value = res.data.shipments || []
    if (res.data.summary) summary.value = res.data.summary
  } catch (err) {
    notify.error(err)
  } finally {
    loading.value = false
  }
}

const fetchSupportingData = async () => {
  try {
    const [prodRes, partRes, invRes, vehRes] = await Promise.all([
      api.get('/api/products'),
      api.get('/api/partners'),
      api.get('/api/sales/invoices'),
      api.get('/api/vehicles')
    ])
    products.value = prodRes.data || []
    partners.value = partRes.data || []
    invoices.value = invRes.data || []
    vehicles.value = vehRes.data?.vehicles || []
  } catch {
    // Non-blocking
  }
}

const selectStatusTab = (val: string) => {
  activeStatus.value = val
  fetchShipments()
}

// Create Modal Handlers
const openCreateModal = async () => {
  await fetchSupportingData()
  showCreateOptional.value = false
  createMode.value = 'standalone'
  selectedInvoiceId.value = 0
  createForm.value = {
    partner_id: 0,
    vehicle_id: 0,
    recipient_name: '',
    recipient_phone: '',
    destination_address: '',
    courier_name: 'Armada Internal',
    driver_name: '',
    vehicle_number: '',
    tracking_code: '',
    initial_status: 'PREPARING',
    estimated_arrival: '',
    notes: '',
    items: [{ product_id: 0, quantity_sent: 1, notes: '' }]
  }
  showCreateModal.value = true
}

const onSelectVehicle = () => {
  const v = vehicles.value.find((item) => item.ID === createForm.value.vehicle_id)
  if (v) {
    createForm.value.courier_name = 'Armada Internal'
    createForm.value.vehicle_number = v.plate_number
    if (v.default_driver) createForm.value.driver_name = v.default_driver
  }
}

const setCreateMode = (mode: 'standalone' | 'invoice') => {
  createMode.value = mode
  if (mode === 'standalone') {
    selectedInvoiceId.value = 0
  }
}

const onSelectPartner = () => {
  const found = partners.value.find((p) => p.ID === createForm.value.partner_id)
  if (found) {
    createForm.value.recipient_name = found.name
    if (found.address) createForm.value.destination_address = found.address
  }
}

const onSelectInvoice = async () => {
  if (!selectedInvoiceId.value) return
  try {
    const res = await api.get(`/api/sales/invoices/${selectedInvoiceId.value}`)
    const inv: Invoice = res.data
    if (inv.partner) {
      createForm.value.partner_id = inv.partner.ID
      createForm.value.recipient_name = inv.partner.name
      createForm.value.destination_address = inv.partner.address || ''
    }
    if (inv.items && inv.items.length > 0) {
      createForm.value.items = inv.items.map((it) => ({
        product_id: it.product_id,
        quantity_sent: it.quantity,
        notes: ''
      }))
    }
  } catch (err) {
    notify.error(err)
  }
}

const addCreateItem = () => {
  createForm.value.items.push({ product_id: 0, quantity_sent: 1, notes: '' })
}

const removeCreateItem = (idx: number) => {
  createForm.value.items.splice(idx, 1)
}

const submitCreateShipment = async () => {
  const validItems = createForm.value.items.filter((it) => it.product_id > 0 && it.quantity_sent > 0)
  if (validItems.length === 0) {
    notify.warning('Pilih minimal satu produk dengan jumlah lebih dari 0.')
    return
  }

  submitting.value = true
  try {
    const payload: Record<string, any> = {
      recipient_name: createForm.value.recipient_name,
      recipient_phone: createForm.value.recipient_phone,
      destination_address: createForm.value.destination_address,
      courier_name: createForm.value.courier_name,
      driver_name: createForm.value.driver_name,
      vehicle_number: createForm.value.vehicle_number,
      tracking_code: createForm.value.tracking_code,
      initial_status: createForm.value.initial_status,
      estimated_arrival: createForm.value.estimated_arrival,
      notes: createForm.value.notes,
      deduct_stock: createMode.value === 'standalone',
      items: validItems
    }
    if (createForm.value.partner_id > 0) payload.partner_id = createForm.value.partner_id
    if (createForm.value.vehicle_id > 0) payload.vehicle_id = createForm.value.vehicle_id
    if (createMode.value === 'invoice' && selectedInvoiceId.value > 0) {
      payload.invoice_id = selectedInvoiceId.value
    }

    await api.post('/api/shipments', payload)
    notify.success('Pengiriman berhasil dibuat', 'Surat jalan & kode tracking telah dicatat.')
    showCreateModal.value = false
    await fetchShipments()
  } catch (err) {
    notify.error(err)
  } finally {
    submitting.value = false
  }
}

// Detail & Tracking Modal Handlers
const loadShipmentDetail = async (id: number) => {
  detailLoading.value = true
  try {
    const res = await api.get(`/api/shipments/${id}`)
    selectedShipment.value = res.data
    const st = res.data.status
    trackingForm.value = {
      status: st === 'PREPARING' ? 'IN_TRANSIT' : 'DELIVERED',
      location: '',
      description: '',
      proof_image_url: ''
    }
  } catch (err) {
    notify.error(err)
  } finally {
    detailLoading.value = false
  }
}

const openDetailModal = async (id: number) => {
  showDetailModal.value = true
  await loadShipmentDetail(id)
}

const handleProofUpload = async (e: Event) => {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !selectedShipment.value) return

  if (file.size > 2 * 1024 * 1024) {
    notify.warning('Ukuran foto maksimal 2MB.')
    input.value = ''
    return
  }

  uploadingProof.value = true
  try {
    const formData = new FormData()
    formData.append('image', file)
    const res = await api.post(`/api/shipments/${selectedShipment.value.ID}/proof`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
    trackingForm.value.proof_image_url = res.data.proof_image_url
    notify.success('Foto bukti berhasil diunggah')
  } catch (err) {
    notify.error(err)
  } finally {
    uploadingProof.value = false
    input.value = ''
  }
}

const submitTrackingUpdate = async () => {
  if (!selectedShipment.value) return
  submittingTracking.value = true
  try {
    await api.post(`/api/shipments/${selectedShipment.value.ID}/tracking`, trackingForm.value)
    notify.success('Tracking berhasil diperbarui')
    await loadShipmentDetail(selectedShipment.value.ID)
    await fetchShipments()
  } catch (err) {
    notify.error(err)
  } finally {
    submittingTracking.value = false
  }
}

// Return Modal Handlers
const openReturnModal = async (id: number) => {
  try {
    const res = await api.get(`/api/shipments/${id}`)
    const shp: Shipment = res.data
    returnTarget.value = shp
    returnForm.value = {
      location: 'Gudang Utama',
      notes: '',
      items: (shp.items || [])
        .filter((it) => it.quantity_sent - it.quantity_returned - (it.quantity_invoiced || 0) > 0)
        .map((it) => ({
          shipment_item_id: it.ID,
          product_name: `${it.product?.sku || ''} — ${it.product?.name || 'Produk'}`,
          quantity_sent: it.quantity_sent,
          quantity_returned: it.quantity_returned,
          max_return: it.quantity_sent - it.quantity_returned - (it.quantity_invoiced || 0),
          quantity: 0,
          condition: 'GOOD',
          reason: ''
        }))
    }
    showReturnModal.value = true
  } catch (err) {
    notify.error(err)
  }
}

const switchToReturnFromDetail = () => {
  if (!selectedShipment.value) return
  const id = selectedShipment.value.ID
  showDetailModal.value = false
  openReturnModal(id)
}

const submitReturnItems = async () => {
  if (!returnTarget.value) return
  const itemsToReturn = returnForm.value.items
    .filter((r) => r.quantity > 0)
    .map((r) => ({
      shipment_item_id: r.shipment_item_id,
      quantity: r.quantity,
      condition: r.condition,
      restock: r.condition === 'GOOD',
      reason: r.reason
    }))

  if (itemsToReturn.length === 0) {
    notify.warning('Masukkan minimal 1 jumlah barang yang masuk kembali.')
    return
  }

  submittingReturn.value = true
  try {
    await api.post(`/api/shipments/${returnTarget.value.ID}/return`, {
      location: returnForm.value.location,
      notes: returnForm.value.notes,
      items: itemsToReturn
    })
    notify.success('Barang masuk kembali berhasil dicatat', 'Stok gudang & timeline tracking telah diperbarui.')
    showReturnModal.value = false
    await fetchShipments()
  } catch (err) {
    notify.error(err)
  } finally {
    submittingReturn.value = false
  }
}

const confirmCancel = async (shp: Shipment) => {
  const ok = window.confirm(
    `Batalkan pengiriman ${shp.shipment_number}?${shp.deduct_stock ? ' Stok produk akan dikembalikan otomatis ke gudang.' : ''}`
  )
  if (!ok) return
  try {
    await api.post(`/api/shipments/${shp.ID}/cancel`)
    notify.success('Pengiriman dibatalkan')
    await fetchShipments()
  } catch (err) {
    notify.error(err)
  }
}

// Invoice from Canvas Shipment Modal
const showInvoiceModal = ref(false)
const submittingInvoice = ref(false)
const invoiceTarget = ref<Shipment | null>(null)
const invoiceForm = ref<{
  partner_id: number
  status: 'UNPAID' | 'PAID'
  is_taxable: boolean
  shipping_cost: number
  discount: number
  notes: string
  items: Array<{
    shipment_item_id: number
    product_name: string
    max_qty: number
    quantity: number
    unit_price: number
  }>
}>({
  partner_id: 0,
  status: 'UNPAID',
  is_taxable: false,
  shipping_cost: 0,
  discount: 0,
  notes: '',
  items: []
})

const openInvoiceModal = async (shipmentId: number) => {
  try {
    await fetchSupportingData()
    const res = await api.get(`/api/shipments/${shipmentId}`)
    const shp: Shipment = res.data
    invoiceTarget.value = shp
    invoiceForm.value = {
      partner_id: shp.partner_id || 0,
      status: 'UNPAID',
      is_taxable: false,
      shipping_cost: 0,
      discount: 0,
      notes: '',
      items: (shp.items || [])
        .filter((it) => it.quantity_sent - it.quantity_returned - (it.quantity_invoiced || 0) > 0)
        .map((it) => ({
          shipment_item_id: it.ID,
          product_name: `${it.product?.sku || ''} — ${it.product?.name || 'Produk'}`,
          max_qty: it.quantity_sent - it.quantity_returned - (it.quantity_invoiced || 0),
          quantity: 0,
          unit_price: it.product?.standard_price || 0
        }))
    }
    showInvoiceModal.value = true
  } catch (err) {
    notify.error(err)
  }
}

const submitCreateInvoice = async () => {
  if (!invoiceTarget.value) return
  const itemsToInvoice = invoiceForm.value.items
    .filter((it) => it.quantity > 0)
    .map((it) => ({
      shipment_item_id: it.shipment_item_id,
      quantity: it.quantity,
      unit_price: it.unit_price
    }))

  if (itemsToInvoice.length === 0) {
    notify.warning('Masukkan minimal 1 jumlah barang yang terjual.')
    return
  }
  if (itemsToInvoice.some((it) => it.unit_price <= 0)) {
    notify.warning('Harga jual harus lebih dari 0 untuk setiap item yang terjual.')
    return
  }

  submittingInvoice.value = true
  try {
    const res = await api.post(`/api/shipments/${invoiceTarget.value.ID}/invoice`, {
      partner_id: invoiceForm.value.partner_id,
      status: invoiceForm.value.status,
      is_taxable: invoiceForm.value.is_taxable,
      shipping_cost: invoiceForm.value.shipping_cost,
      discount: invoiceForm.value.discount,
      notes: invoiceForm.value.notes,
      items: itemsToInvoice
    })
    notify.success(`Faktur ${res.data.invoice_number} diterbitkan`, 'Stok gudang tidak dipotong ulang.')
    showInvoiceModal.value = false
    await fetchShipments()
  } catch (err) {
    notify.error(err)
  } finally {
    submittingInvoice.value = false
  }
}

// Helpers
const copyTrackingLink = async (code: string) => {
  const url = `${window.location.origin}/track/${encodeURIComponent(code)}`
  try {
    await navigator.clipboard.writeText(url)
    notify.success('Link tracking disalin', url)
  } catch {
    notify.info('Link tracking', url)
  }
}

const canRecordReturn = (shp: Shipment) => {
  if (shp.status === 'CANCELLED' || shp.status === 'RETURNED') return false
  return totalRemaining(shp) > 0
}

const canCreateInvoice = (shp: Shipment) => {
  if (!shp.deduct_stock) return false
  if (shp.status === 'CANCELLED' || shp.status === 'RETURNED') return false
  return totalRemaining(shp) > 0
}

const totalSent = (shp: Shipment) => (shp.items || []).reduce((acc, it) => acc + it.quantity_sent, 0)
const totalInvoiced = (shp: Shipment) => (shp.items || []).reduce((acc, it) => acc + (it.quantity_invoiced || 0), 0)
const totalReturned = (shp: Shipment) => (shp.items || []).reduce((acc, it) => acc + it.quantity_returned, 0)
const totalRemaining = (shp: Shipment) => Math.max(0, totalSent(shp) - totalInvoiced(shp) - totalReturned(shp))
const latestLocation = (shp: Shipment) => shp.tracking_logs?.[0]?.location || ''

const statusLabel = (status: string) => {
  switch (status) {
    case 'PREPARING': return 'Disiapkan'
    case 'IN_TRANSIT': return 'Dalam Pengiriman'
    case 'DELIVERED': return 'Terkirim'
    case 'PARTIAL_RETURN': return 'Kembali Sebagian'
    case 'RETURNED': return 'Kembali Penuh'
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
    case 'CANCELLED': return 'bg-slate-100 text-slate-500 border-slate-200'
    default: return 'bg-slate-100 text-slate-600 border-slate-200'
  }
}

const statusDotClass = (status: string) => {
  switch (status) {
    case 'PREPARING': return 'bg-amber-500'
    case 'IN_TRANSIT': return 'bg-blue-600'
    case 'DELIVERED': return 'bg-emerald-600'
    case 'PARTIAL_RETURN': return 'bg-orange-500'
    case 'RETURNED': return 'bg-rose-600'
    default: return 'bg-slate-400'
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
  fetchShipments()
})
</script>
