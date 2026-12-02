<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
      <div>
        <h2 class="text-2xl font-bold text-slate-800">Manajemen Kendaraan (Armada)</h2>
        <p class="text-slate-500 text-sm mt-1">
          Kelola armada pengiriman, ketersediaan otomatis, pengingat STNK/KIR, serta riwayat servis &amp; operasional.
        </p>
      </div>
      <button
        @click="openFormModal(null)"
        class="inline-flex items-center gap-2 px-4 py-2.5 bg-gradient-to-r from-rose-700 to-red-800 hover:from-rose-600 hover:to-red-700 text-white text-sm font-semibold rounded-xl shadow-md shadow-rose-900/15 transition-all cursor-pointer"
      >
        <Plus class="w-4 h-4" />
        <span>Tambah Kendaraan</span>
      </button>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-slate-100 border border-slate-200 flex items-center justify-center shrink-0">
          <CarFront class="w-5 h-5 text-slate-700" />
        </div>
        <div>
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Total Armada</p>
          <p class="text-xl font-bold text-slate-900 mt-0.5">{{ summary.total }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-emerald-50 border border-emerald-100 flex items-center justify-center shrink-0">
          <CheckCircle2 class="w-5 h-5 text-emerald-600" />
        </div>
        <div>
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Tersedia</p>
          <p class="text-xl font-bold text-emerald-700 mt-0.5">{{ summary.available }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center shrink-0">
          <Truck class="w-5 h-5 text-blue-600" />
        </div>
        <div>
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Sedang Mengirim</p>
          <p class="text-xl font-bold text-blue-700 mt-0.5">{{ summary.on_delivery }}</p>
        </div>
      </div>

      <div class="bg-white rounded-xl shadow-sm border border-slate-200 p-4 flex items-center gap-3.5">
        <div class="w-11 h-11 rounded-xl bg-amber-50 border border-amber-100 flex items-center justify-center shrink-0">
          <AlertTriangle class="w-5 h-5 text-amber-600" />
        </div>
        <div>
          <p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wide">Servis / STNK &amp; KIR</p>
          <p class="text-xl font-bold text-amber-700 mt-0.5">{{ summary.attention }}</p>
        </div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="bg-white rounded-xl border border-slate-200 shadow-sm p-4 space-y-3">
      <div class="flex flex-col sm:flex-row gap-3 items-stretch sm:items-center">
        <div class="flex bg-slate-100 p-1 rounded-lg shrink-0">
          <button
            @click="switchRecordTab('active')"
            class="px-3 py-1.5 rounded-md text-xs font-semibold transition-all cursor-pointer"
            :class="recordTab === 'active' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-700'"
          >
            Armada Aktif
          </button>
          <button
            @click="switchRecordTab('trash')"
            class="px-3 py-1.5 rounded-md text-xs font-semibold transition-all cursor-pointer"
            :class="recordTab === 'trash' ? 'bg-white text-rose-700 shadow-sm' : 'text-slate-500 hover:text-slate-700'"
          >
            Arsip
          </button>
        </div>

        <div class="relative flex-1">
          <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            v-model="searchQuery"
            @input="debouncedFetch"
            type="text"
            placeholder="Cari plat nomor, merek/model, jenis, atau nama sopir..."
            class="pl-9 pr-3 py-2 w-full border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 focus:border-transparent outline-none"
          />
        </div>

        <select
          v-if="recordTab === 'active'"
          v-model="filterStatus"
          @change="fetchVehicles"
          class="px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
        >
          <option value="ALL">Semua Status</option>
          <option value="AVAILABLE">Tersedia</option>
          <option value="ON_DELIVERY">Sedang Mengirim</option>
          <option value="MAINTENANCE">Servis / Perbaikan</option>
          <option value="INACTIVE">Tidak Aktif</option>
        </select>
      </div>
    </div>

    <!-- Vehicles Table -->
    <div class="bg-white rounded-xl shadow-sm border border-slate-200 overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-slate-200">
          <thead class="bg-slate-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Plat &amp; Kendaraan</th>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Sopir Tetap</th>
              <th class="px-4 py-3 text-center text-xs font-semibold text-slate-500 uppercase tracking-wider">Status</th>
              <th class="px-4 py-3 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Pajak STNK &amp; Uji KIR</th>
              <th class="px-4 py-3 text-right text-xs font-semibold text-slate-500 uppercase tracking-wider">Odometer</th>
              <th class="px-4 py-3 text-right text-xs font-semibold text-slate-500 uppercase tracking-wider">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 bg-white">
            <tr v-if="loading">
              <td colspan="6" class="px-4 py-12 text-center text-slate-400 text-sm">
                <Loader2 class="w-7 h-7 animate-spin mx-auto mb-2 text-rose-600" />
                Memuat data kendaraan...
              </td>
            </tr>
            <tr v-else-if="vehicles.length === 0">
              <td colspan="6" class="px-4 py-12 text-center text-slate-500 text-sm">
                Belum ada data kendaraan.
              </td>
            </tr>
            <tr v-else v-for="v in vehicles" :key="v.ID" class="hover:bg-slate-50/80 transition-colors">
              <td class="px-4 py-3.5 align-top">
                <div class="flex items-center gap-2">
                  <span class="px-2 py-0.5 rounded bg-slate-900 text-white font-mono text-xs font-bold tracking-wider">
                    {{ v.plate_number }}
                  </span>
                  <span class="px-2 py-0.5 rounded bg-slate-100 text-slate-600 text-[11px] font-semibold">
                    {{ v.type }}
                  </span>
                </div>
                <div class="text-sm font-bold text-slate-800 mt-1">{{ v.name }}</div>
                <div v-if="v.capacity_kg > 0" class="text-[11px] text-slate-400">
                  Kapasitas: {{ formatNumber(v.capacity_kg) }} kg
                </div>
              </td>

              <td class="px-4 py-3.5 align-top">
                <div class="text-sm font-semibold text-slate-800">{{ v.default_driver || '-' }}</div>
                <div v-if="v.driver_phone" class="text-xs text-slate-500">{{ v.driver_phone }}</div>
              </td>

              <td class="px-4 py-3.5 align-top text-center whitespace-nowrap">
                <span class="inline-flex px-2.5 py-1 rounded-full text-xs font-bold border" :class="statusBadgeClass(v.status)">
                  {{ statusLabel(v.status) }}
                </span>
              </td>

              <td class="px-4 py-3.5 align-top text-xs space-y-1">
                <div class="flex items-center gap-1.5">
                  <span class="text-slate-400 w-10">STNK:</span>
                  <span class="font-medium" :class="expiryTextClass(v.stnk_expiry)">
                    {{ formatDateOnly(v.stnk_expiry) }}
                  </span>
                  <span v-if="expiryTag(v.stnk_expiry)" class="px-1.5 py-0.5 rounded text-[10px] font-bold" :class="expiryBadgeClass(v.stnk_expiry)">
                    {{ expiryTag(v.stnk_expiry) }}
                  </span>
                </div>
                <div class="flex items-center gap-1.5">
                  <span class="text-slate-400 w-10">KIR:</span>
                  <span class="font-medium" :class="expiryTextClass(v.kir_expiry)">
                    {{ formatDateOnly(v.kir_expiry) }}
                  </span>
                  <span v-if="expiryTag(v.kir_expiry)" class="px-1.5 py-0.5 rounded text-[10px] font-bold" :class="expiryBadgeClass(v.kir_expiry)">
                    {{ expiryTag(v.kir_expiry) }}
                  </span>
                </div>
              </td>

              <td class="px-4 py-3.5 align-top text-right text-sm font-mono font-semibold text-slate-700 whitespace-nowrap">
                {{ formatNumber(v.odometer_km || 0) }} km
              </td>

              <td class="px-4 py-3.5 align-top text-right whitespace-nowrap">
                <div class="flex items-center justify-end gap-1.5">
                  <button
                    @click="openDetailModal(v.ID)"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-indigo-50 text-indigo-700 hover:bg-indigo-100 border border-indigo-200 rounded-lg text-xs font-semibold cursor-pointer"
                    title="Riwayat Servis & Pengiriman"
                  >
                    <Wrench class="w-3.5 h-3.5" />
                    <span>Servis &amp; Log</span>
                  </button>

                  <template v-if="recordTab === 'active'">
                    <button
                      @click="openFormModal(v)"
                      class="px-2.5 py-1.5 bg-slate-100 text-slate-700 hover:bg-slate-200 border border-slate-200 rounded-lg text-xs font-semibold cursor-pointer"
                    >
                      Edit
                    </button>
                    <button
                      @click="archiveVehicle(v)"
                      class="p-1.5 bg-red-50 text-red-700 hover:bg-red-100 border border-red-200 rounded-lg text-xs cursor-pointer"
                      title="Arsipkan Kendaraan"
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </button>
                  </template>
                  <button
                    v-else
                    @click="restoreVehicle(v)"
                    class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 border border-emerald-200 rounded-lg text-xs font-semibold cursor-pointer"
                  >
                    <RotateCcw class="w-3.5 h-3.5" />
                    <span>Pulihkan</span>
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL TAMBAH / EDIT KENDARAAN                                          -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showFormModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-2xl max-h-[92vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <h3 class="text-lg font-bold text-slate-900">
            {{ editingVehicle ? 'Edit Data Kendaraan' : 'Tambah Kendaraan Baru' }}
          </h3>
          <button @click="showFormModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="submitVehicleForm" class="p-6 overflow-y-auto space-y-4 flex-1">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Nomor Polisi <span class="text-red-500">*</span></label>
              <input
                v-model="vehicleForm.plate_number"
                required
                type="text"
                placeholder="Contoh: L 1234 AB"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm font-mono uppercase focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Nama / Merek &amp; Model <span class="text-red-500">*</span></label>
              <input
                v-model="vehicleForm.name"
                required
                type="text"
                placeholder="Contoh: Mitsubishi Colt Diesel FE 74"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Jenis Kendaraan</label>
              <select
                v-model="vehicleForm.type"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
              >
                <option value="Pickup">Pickup</option>
                <option value="Box / Blind Van">Box / Blind Van</option>
                <option value="Truk Engkel (CDE)">Truk Engkel (CDE)</option>
                <option value="Truk Double (CDD)">Truk Double (CDD)</option>
                <option value="Fuso / Tronton">Fuso / Tronton</option>
                <option value="Motor">Motor</option>
                <option value="Lainnya">Lainnya</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Status Kendaraan</label>
              <select
                v-model="vehicleForm.status"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white focus:ring-2 focus:ring-rose-500 outline-none"
              >
                <option value="AVAILABLE">Tersedia (AVAILABLE)</option>
                <option value="ON_DELIVERY">Sedang Mengirim (ON_DELIVERY)</option>
                <option value="MAINTENANCE">Servis / Perbaikan (MAINTENANCE)</option>
                <option value="INACTIVE">Tidak Aktif (INACTIVE)</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Sopir Tetap / Penanggung Jawab</label>
              <input
                v-model="vehicleForm.default_driver"
                type="text"
                placeholder="Nama sopir"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">No. HP Sopir</label>
              <input
                v-model="vehicleForm.driver_phone"
                type="text"
                placeholder="08xxxxxxxxxx"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Kapasitas Angkut (Kg)</label>
              <input
                v-model.number="vehicleForm.capacity_kg"
                type="number"
                min="0"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Odometer Saat Ini (Km)</label>
              <input
                v-model.number="vehicleForm.odometer_km"
                type="number"
                min="0"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Masa Berlaku STNK</label>
              <input
                v-model="vehicleForm.stnk_expiry"
                type="date"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 mb-1">Masa Berlaku Uji KIR</label>
              <input
                v-model="vehicleForm.kir_expiry"
                type="date"
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              />
            </div>

            <div class="sm:col-span-2">
              <label class="block text-xs font-semibold text-slate-700 mb-1">Catatan</label>
              <textarea
                v-model="vehicleForm.notes"
                rows="2"
                placeholder="Catatan kondisi kendaraan, nomor rangka, dll."
                class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm focus:ring-2 focus:ring-rose-500 outline-none"
              ></textarea>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-slate-100">
            <button
              type="button"
              @click="showFormModal = false"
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
              <span>{{ editingVehicle ? 'Simpan Perubahan' : 'Simpan Kendaraan' }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <!-- MODAL DETAIL KENDARAAN (SERVIS & RIWAYAT PENGIRIMAN)                   -->
    <!-- ═══════════════════════════════════════════════════════════════════════ -->
    <div v-if="showDetailModal" class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-sm flex items-center justify-center p-3 sm:p-6">
      <div class="bg-white rounded-2xl shadow-2xl border border-slate-200 w-full max-w-4xl max-h-[92vh] flex flex-col overflow-hidden">
        <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <div v-if="detailData">
            <div class="flex items-center gap-2">
              <span class="px-2.5 py-0.5 rounded bg-slate-900 text-white font-mono text-sm font-bold">
                {{ detailData.vehicle.plate_number }}
              </span>
              <h3 class="text-lg font-bold text-slate-900">{{ detailData.vehicle.name }}</h3>
              <span class="px-2.5 py-0.5 rounded-full text-xs font-bold border" :class="statusBadgeClass(detailData.vehicle.status)">
                {{ statusLabel(detailData.vehicle.status) }}
              </span>
            </div>
            <p class="text-xs text-slate-500 mt-1">
              Sopir: {{ detailData.vehicle.default_driver || '-' }} • Odometer: {{ formatNumber(detailData.vehicle.odometer_km) }} km • Total Biaya Perawatan: <strong class="text-rose-700">Rp {{ formatNumber(detailData.total_maintenance_cost) }}</strong>
            </p>
          </div>
          <button @click="showDetailModal = false" class="p-2 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">
            <X class="w-5 h-5" />
          </button>
        </div>

        <div v-if="detailLoading" class="p-12 text-center text-slate-400">
          <Loader2 class="w-8 h-8 animate-spin mx-auto mb-2 text-rose-600" />
          Memuat detail kendaraan...
        </div>

        <div v-else-if="detailData" class="p-6 overflow-y-auto space-y-5 flex-1">
          <!-- Tabs -->
          <div class="flex gap-2 border-b border-slate-200 pb-2">
            <button
              @click="detailTab = 'maintenance'"
              class="px-4 py-2 rounded-lg text-xs font-bold cursor-pointer transition-colors"
              :class="detailTab === 'maintenance' ? 'bg-rose-700 text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200'"
            >
              Riwayat Servis &amp; Biaya ({{ detailData.vehicle.maintenance_logs?.length || 0 }})
            </button>
            <button
              @click="detailTab = 'shipments'"
              class="px-4 py-2 rounded-lg text-xs font-bold cursor-pointer transition-colors"
              :class="detailTab === 'shipments' ? 'bg-rose-700 text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200'"
            >
              Riwayat Pengiriman ({{ detailData.shipments?.length || 0 }})
            </button>
          </div>

          <!-- Tab 1: Servis & Biaya -->
          <div v-if="detailTab === 'maintenance'" class="space-y-5">
            <!-- Form Tambah Log Servis -->
            <form @submit.prevent="submitMaintenanceLog" class="bg-indigo-50/60 border border-indigo-200 rounded-xl p-4 space-y-3">
              <h4 class="text-sm font-bold text-indigo-950 flex items-center gap-2">
                <Wrench class="w-4 h-4 text-indigo-600" />
                <span>Catat Servis / Biaya Operasional</span>
              </h4>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Tanggal</label>
                  <input v-model="maintForm.maintenance_date" type="date" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Kategori</label>
                  <select v-model="maintForm.category" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
                    <option value="SERVIS_RUTIN">Servis Rutin (Oli / Tune Up)</option>
                    <option value="PERBAIKAN">Perbaikan / Ganti Sparepart</option>
                    <option value="PAJAK_STNK">Perpanjangan Pajak / STNK</option>
                    <option value="UJI_KIR">Uji KIR</option>
                    <option value="BBM_TOL">BBM / Tol</option>
                    <option value="LAINNYA">Lainnya</option>
                  </select>
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Biaya (Rp)</label>
                  <input v-model.number="maintForm.cost" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div class="sm:col-span-2">
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Keterangan Pekerjaan <span class="text-red-500">*</span></label>
                  <input v-model="maintForm.description" required type="text" placeholder="Contoh: Ganti oli mesin + filter oli + cek rem" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Odometer (Km)</label>
                  <input v-model.number="maintForm.odometer_km" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Bengkel / Vendor</label>
                  <input v-model="maintForm.vendor" type="text" placeholder="Nama bengkel" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Jadwal Servis Berikutnya</label>
                  <input v-model="maintForm.next_service_date" type="date" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-700 mb-1">Ubah Status Kendaraan</label>
                  <select v-model="maintForm.set_vehicle_status" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
                    <option value="">(Tetap seperti sekarang)</option>
                    <option value="MAINTENANCE">Set ke Servis (MAINTENANCE)</option>
                    <option value="AVAILABLE">Set ke Tersedia (AVAILABLE)</option>
                  </select>
                </div>
              </div>
              <div class="flex justify-end">
                <button
                  type="submit"
                  :disabled="submittingMaint"
                  class="inline-flex items-center gap-1.5 px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-bold rounded-lg disabled:opacity-60 cursor-pointer"
                >
                  <Loader2 v-if="submittingMaint" class="w-3.5 h-3.5 animate-spin" />
                  <span>Simpan Catatan Perawatan</span>
                </button>
              </div>
            </form>

            <!-- Daftar Log Perawatan -->
            <div v-if="!detailData.vehicle.maintenance_logs || detailData.vehicle.maintenance_logs.length === 0" class="text-center py-8 text-sm text-slate-400">
              Belum ada riwayat perawatan untuk kendaraan ini.
            </div>
            <div v-else class="space-y-2.5">
              <div
                v-for="m in detailData.vehicle.maintenance_logs"
                :key="m.ID"
                class="bg-white border border-slate-200 rounded-xl p-3.5 flex flex-wrap items-start justify-between gap-3"
              >
                <div class="space-y-1">
                  <div class="flex items-center gap-2">
                    <span class="px-2 py-0.5 rounded bg-slate-100 text-slate-700 text-[10px] font-bold uppercase">
                      {{ m.category.replace('_', ' ') }}
                    </span>
                    <span class="text-xs text-slate-500">{{ formatDateOnly(m.maintenance_date) }}</span>
                    <span v-if="m.odometer_km > 0" class="text-xs font-mono text-slate-500">• {{ formatNumber(m.odometer_km) }} km</span>
                  </div>
                  <p class="text-sm font-semibold text-slate-800">{{ m.description }}</p>
                  <p class="text-xs text-slate-500">
                    <span v-if="m.vendor">Bengkel: {{ m.vendor }}</span>
                    <span v-if="m.next_service_date" class="ml-2 text-indigo-600 font-medium">
                      • Servis berikutnya: {{ formatDateOnly(m.next_service_date) }}
                    </span>
                  </p>
                </div>
                <div class="text-right">
                  <div class="text-sm font-bold text-rose-700">Rp {{ formatNumber(m.cost) }}</div>
                  <div class="text-[11px] text-slate-400">oleh {{ m.recorded_by || 'system' }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Tab 2: Riwayat Pengiriman -->
          <div v-else>
            <div v-if="!detailData.shipments || detailData.shipments.length === 0" class="text-center py-8 text-sm text-slate-400">
              Kendaraan ini belum memiliki riwayat pengiriman.
            </div>
            <div v-else class="border border-slate-200 rounded-xl overflow-hidden">
              <table class="min-w-full divide-y divide-slate-200 text-xs">
                <thead class="bg-slate-50 text-slate-500">
                  <tr>
                    <th class="px-3 py-2 text-left">Surat Jalan &amp; Resi</th>
                    <th class="px-3 py-2 text-left">Penerima</th>
                    <th class="px-3 py-2 text-center">Status</th>
                    <th class="px-3 py-2 text-right">Tanggal</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100 bg-white">
                  <tr v-for="s in detailData.shipments" :key="s.ID">
                    <td class="px-3 py-2.5">
                      <router-link :to="`/print/shipment/${s.ID}`" class="font-mono font-bold text-indigo-700 hover:underline">
                        {{ s.shipment_number }}
                      </router-link>
                      <div class="text-[11px] font-mono text-slate-400">{{ s.tracking_code }}</div>
                    </td>
                    <td class="px-3 py-2.5 font-semibold text-slate-800">{{ s.recipient_name }}</td>
                    <td class="px-3 py-2.5 text-center font-bold text-slate-700">{{ s.status }}</td>
                    <td class="px-3 py-2.5 text-right text-slate-500">{{ formatDateOnly(s.CreatedAt) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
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
  CarFront,
  CheckCircle2,
  Truck,
  AlertTriangle,
  Search,
  Wrench,
  Trash2,
  RotateCcw,
  X,
  Loader2
} from '@lucide/vue'

interface MaintenanceLog {
  ID: number
  maintenance_date: string
  category: string
  description: string
  cost: number
  odometer_km: number
  vendor: string
  next_service_date?: string
  recorded_by: string
}

interface Vehicle {
  ID: number
  plate_number: string
  name: string
  type: string
  capacity_kg: number
  default_driver: string
  driver_phone: string
  status: string
  stnk_expiry?: string
  kir_expiry?: string
  odometer_km: number
  notes: string
  maintenance_logs?: MaintenanceLog[]
}

const vehicles = ref<Vehicle[]>([])
const loading = ref(false)
const recordTab = ref<'active' | 'trash'>('active')
const filterStatus = ref('ALL')
const searchQuery = ref('')
const summary = ref({
  total: 0,
  available: 0,
  on_delivery: 0,
  maintenance: 0,
  inactive: 0,
  attention: 0
})

// Form Modal
const showFormModal = ref(false)
const editingVehicle = ref<Vehicle | null>(null)
const submitting = ref(false)
const vehicleForm = ref({
  plate_number: '',
  name: '',
  type: 'Pickup',
  capacity_kg: 1000,
  default_driver: '',
  driver_phone: '',
  status: 'AVAILABLE',
  stnk_expiry: '',
  kir_expiry: '',
  odometer_km: 0,
  notes: ''
})

// Detail Modal
const showDetailModal = ref(false)
const detailLoading = ref(false)
const detailTab = ref<'maintenance' | 'shipments'>('maintenance')
const detailData = ref<{
  vehicle: Vehicle
  shipments: any[]
  total_maintenance_cost: number
} | null>(null)

const submittingMaint = ref(false)
const maintForm = ref({
  maintenance_date: new Date().toISOString().slice(0, 10),
  category: 'SERVIS_RUTIN',
  description: '',
  cost: 0,
  odometer_km: 0,
  vendor: '',
  next_service_date: '',
  set_vehicle_status: ''
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
const debouncedFetch = () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => fetchVehicles(), 300)
}

const fetchVehicles = async () => {
  loading.value = true
  try {
    const params: Record<string, string> = { status: recordTab.value }
    if (recordTab.value === 'active' && filterStatus.value !== 'ALL') {
      params.availability = filterStatus.value
    }
    if (searchQuery.value.trim()) params.search = searchQuery.value.trim()
    const res = await api.get('/api/vehicles', { params })
    vehicles.value = res.data.vehicles || []
    if (res.data.summary) summary.value = res.data.summary
  } catch (err) {
    notify.error(err)
  } finally {
    loading.value = false
  }
}

const switchRecordTab = (tab: 'active' | 'trash') => {
  recordTab.value = tab
  fetchVehicles()
}

const toInputDate = (iso?: string) => (iso ? iso.slice(0, 10) : '')

const openFormModal = (v: Vehicle | null) => {
  editingVehicle.value = v
  if (v) {
    vehicleForm.value = {
      plate_number: v.plate_number,
      name: v.name,
      type: v.type || 'Pickup',
      capacity_kg: v.capacity_kg || 0,
      default_driver: v.default_driver || '',
      driver_phone: v.driver_phone || '',
      status: v.status || 'AVAILABLE',
      stnk_expiry: toInputDate(v.stnk_expiry),
      kir_expiry: toInputDate(v.kir_expiry),
      odometer_km: v.odometer_km || 0,
      notes: v.notes || ''
    }
  } else {
    vehicleForm.value = {
      plate_number: '',
      name: '',
      type: 'Pickup',
      capacity_kg: 1000,
      default_driver: '',
      driver_phone: '',
      status: 'AVAILABLE',
      stnk_expiry: '',
      kir_expiry: '',
      odometer_km: 0,
      notes: ''
    }
  }
  showFormModal.value = true
}

const submitVehicleForm = async () => {
  submitting.value = true
  try {
    if (editingVehicle.value) {
      await api.put(`/api/vehicles/${editingVehicle.value.ID}`, vehicleForm.value)
      notify.success('Data kendaraan berhasil diperbarui')
    } else {
      await api.post('/api/vehicles', vehicleForm.value)
      notify.success('Kendaraan baru berhasil ditambahkan')
    }
    showFormModal.value = false
    await fetchVehicles()
  } catch (err) {
    notify.error(err)
  } finally {
    submitting.value = false
  }
}

const archiveVehicle = async (v: Vehicle) => {
  if (!window.confirm(`Arsipkan kendaraan ${v.plate_number} (${v.name})?`)) return
  try {
    await api.delete(`/api/vehicles/${v.ID}`)
    notify.success('Kendaraan diarsipkan')
    await fetchVehicles()
  } catch (err) {
    notify.error(err)
  }
}

const restoreVehicle = async (v: Vehicle) => {
  try {
    await api.post(`/api/vehicles/${v.ID}/restore`)
    notify.success('Kendaraan berhasil dipulihkan')
    await fetchVehicles()
  } catch (err) {
    notify.error(err)
  }
}

const loadVehicleDetail = async (id: number) => {
  detailLoading.value = true
  try {
    const res = await api.get(`/api/vehicles/${id}`)
    detailData.value = res.data
    maintForm.value = {
      maintenance_date: new Date().toISOString().slice(0, 10),
      category: 'SERVIS_RUTIN',
      description: '',
      cost: 0,
      odometer_km: res.data.vehicle?.odometer_km || 0,
      vendor: '',
      next_service_date: '',
      set_vehicle_status: ''
    }
  } catch (err) {
    notify.error(err)
  } finally {
    detailLoading.value = false
  }
}

const openDetailModal = async (id: number) => {
  detailTab.value = 'maintenance'
  showDetailModal.value = true
  await loadVehicleDetail(id)
}

const submitMaintenanceLog = async () => {
  if (!detailData.value) return
  submittingMaint.value = true
  try {
    await api.post(`/api/vehicles/${detailData.value.vehicle.ID}/maintenance`, maintForm.value)
    notify.success('Catatan perawatan berhasil disimpan')
    await loadVehicleDetail(detailData.value.vehicle.ID)
    await fetchVehicles()
  } catch (err) {
    notify.error(err)
  } finally {
    submittingMaint.value = false
  }
}

// Helpers
const statusLabel = (s: string) => {
  switch (s) {
    case 'AVAILABLE': return 'Tersedia'
    case 'ON_DELIVERY': return 'Sedang Mengirim'
    case 'MAINTENANCE': return 'Servis / Perbaikan'
    case 'INACTIVE': return 'Tidak Aktif'
    default: return s
  }
}

const statusBadgeClass = (s: string) => {
  switch (s) {
    case 'AVAILABLE': return 'bg-emerald-50 text-emerald-700 border-emerald-200'
    case 'ON_DELIVERY': return 'bg-blue-50 text-blue-700 border-blue-200'
    case 'MAINTENANCE': return 'bg-amber-50 text-amber-800 border-amber-200'
    default: return 'bg-slate-100 text-slate-500 border-slate-200'
  }
}

const getExpiryState = (raw?: string): 'EXPIRED' | 'SOON' | 'OK' => {
  if (!raw) return 'OK'
  const diffDays = Math.ceil((new Date(raw).getTime() - Date.now()) / (1000 * 60 * 60 * 24))
  if (diffDays < 0) return 'EXPIRED'
  if (diffDays <= 30) return 'SOON'
  return 'OK'
}

const expiryTag = (raw?: string) => {
  const st = getExpiryState(raw)
  if (st === 'EXPIRED') return 'Habis'
  if (st === 'SOON') return 'Segera'
  return ''
}

const expiryTextClass = (raw?: string) => {
  const st = getExpiryState(raw)
  if (st === 'EXPIRED') return 'text-red-600 font-bold'
  if (st === 'SOON') return 'text-amber-700 font-bold'
  return 'text-slate-600'
}

const expiryBadgeClass = (raw?: string) => {
  const st = getExpiryState(raw)
  if (st === 'EXPIRED') return 'bg-red-100 text-red-700'
  return 'bg-amber-100 text-amber-800'
}

const formatNumber = (n: number) => new Intl.NumberFormat('id-ID').format(n || 0)

const formatDateOnly = (raw?: string) => {
  if (!raw) return '-'
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric'
  }).format(new Date(raw))
}

onMounted(() => {
  fetchVehicles()
})
</script>
