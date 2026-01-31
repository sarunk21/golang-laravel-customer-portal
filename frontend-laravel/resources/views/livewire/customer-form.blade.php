<div class="max-w-4xl mx-auto py-6">
    <!-- Header -->
    <div class="mb-8 text-center">
        <h1 class="text-3xl font-bold text-gray-800">Registration Form</h1>
        <p class="text-gray-500 mt-2">Please fill in your details and family members.</p>
    </div>

    @if (session()->has('message'))
        <div class="bg-green-100 border-l-4 border-green-500 text-green-700 p-4 mb-6 rounded shadow-sm" role="alert">
            <p class="font-bold">Success</p>
            <p>{{ session('message') }}</p>
        </div>
    @endif
    @if (session()->has('error'))
        <div class="bg-red-100 border-l-4 border-red-500 text-red-700 p-4 mb-6 rounded shadow-sm" role="alert">
            <p class="font-bold">Error</p>
            <p>{{ session('error') }}</p>
        </div>
    @endif

    <div class="bg-white rounded-2xl shadow-xl overflow-hidden border border-gray-100">
        <!-- Form Header Decor -->
        <div class="h-2 bg-gradient-to-r from-blue-500 to-indigo-600"></div>

        <form wire:submit.prevent="submit" class="p-8">
            <!-- User Section -->
            <div class="mb-8">
                <h2 class="text-xl font-bold text-gray-800 border-b pb-2 mb-6">User Details</h2>

                <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                    <!-- Name -->
                    <div class="col-span-2 md:col-span-1">
                        <label class="block text-sm font-medium text-gray-700 mb-2">Nama <span class="text-red-500">*</span></label>
                        <input wire:model.defer="name" type="text" placeholder="Masukan nama anda"
                            class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors shadow-sm @error('name') border-red-500 @enderror">
                        @error('name') <span class="text-red-500 text-xs mt-1">{{ $message }}</span> @enderror
                    </div>

                    <!-- Email -->
                    <div class="col-span-2 md:col-span-1">
                        <label class="block text-sm font-medium text-gray-700 mb-2">Email <span class="text-red-500">*</span></label>
                        <input wire:model.defer="email" type="email" placeholder="email@example.com"
                            class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors shadow-sm @error('email') border-red-500 @enderror">
                        @error('email') <span class="text-red-500 text-xs mt-1">{{ $message }}</span> @enderror
                    </div>

                    <!-- Phone -->
                    <div class="col-span-2 md:col-span-1">
                        <label class="block text-sm font-medium text-gray-700 mb-2">Phone Number <span class="text-red-500">*</span></label>
                        <input wire:model.defer="phone_number" type="text" placeholder="0812..."
                            class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors shadow-sm @error('phone_number') border-red-500 @enderror">
                        @error('phone_number') <span class="text-red-500 text-xs mt-1">{{ $message }}</span> @enderror
                    </div>

                    <!-- DOB -->
                    <div class="col-span-2 md:col-span-1">
                        <label class="block text-sm font-medium text-gray-700 mb-2">Tanggal Lahir <span class="text-red-500">*</span></label>
                        <input wire:model.defer="dob" type="date"
                            class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors shadow-sm @error('dob') border-red-500 @enderror">
                        @error('dob') <span class="text-red-500 text-xs mt-1">{{ $message }}</span> @enderror
                    </div>

                    <!-- Nationality -->
                    <div class="col-span-2">
                        <label class="block text-sm font-medium text-gray-700 mb-2">Kewarganegaraan <span class="text-red-500">*</span></label>
                        <select wire:model.defer="nationality_id"
                            class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors shadow-sm @error('nationality_id') border-red-500 @enderror">
                            <option value="">Pilih kewarganegaraan</option>
                            @foreach($nationalities as $nationality)
                                <option value="{{ $nationality['id'] }}">{{ $nationality['name'] }} ({{ $nationality['code'] }})</option>
                            @endforeach
                        </select>
                        @error('nationality_id') <span class="text-red-500 text-xs mt-1">{{ $message }}</span> @enderror
                    </div>
                </div>
            </div>

            <!-- Family Section -->
            <div class="mb-8">
                <div class="flex justify-between items-center border-b pb-2 mb-6">
                    <h2 class="text-xl font-bold text-gray-800">Keluarga</h2>
                    <button type="button" wire:click="addFamily"
                        class="text-sm font-semibold text-blue-600 hover:text-blue-800 transition-colors flex items-center gap-1">
                        + Tambah Keluarga
                    </button>
                </div>

                <div class="space-y-4">
                    @foreach($families as $index => $family)
                        <div class="grid grid-cols-1 md:grid-cols-12 gap-4 items-end bg-gray-50 p-4 rounded-xl border border-gray-200 animate-fade-in-down">

                            <!-- Name -->
                            <div class="md:col-span-4">
                                <label class="block text-xs font-semibold text-gray-500 mb-1 uppercase tracking-wider">Nama</label>
                                <input wire:model.defer="families.{{ $index }}.name" type="text" placeholder="Masukan Nama"
                                    class="w-full px-3 py-2 rounded-md border border-gray-300 focus:ring-1 focus:ring-blue-500 focus:border-blue-500 text-sm">
                                @error("families.{$index}.name") <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                            </div>

                            <!-- Relationship -->
                            <div class="md:col-span-3">
                                <label class="block text-xs font-semibold text-gray-500 mb-1 uppercase tracking-wider">Relationship</label>
                                <select wire:model.defer="families.{{ $index }}.relationship"
                                    class="w-full px-3 py-2 rounded-md border border-gray-300 focus:ring-1 focus:ring-blue-500 focus:border-blue-500 text-sm">
                                    <option value="">Select</option>
                                    <option value="Father">Father</option>
                                    <option value="Mother">Mother</option>
                                    <option value="Spouse">Spouse</option>
                                    <option value="Sibling">Sibling</option>
                                    <option value="Child">Child</option>
                                </select>
                                @error("families.{$index}.relationship") <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                            </div>

                            <!-- DOB -->
                            <div class="md:col-span-3">
                                <label class="block text-xs font-semibold text-gray-500 mb-1 uppercase tracking-wider">Tanggal Lahir</label>
                                <input wire:model.defer="families.{{ $index }}.dob" type="date"
                                    class="w-full px-3 py-2 rounded-md border border-gray-300 focus:ring-1 focus:ring-blue-500 focus:border-blue-500 text-sm">
                                @error("families.{$index}.dob") <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                            </div>

                            <!-- Remove Button -->
                            <div class="md:col-span-2 text-right md:text-center">
                                <button type="button" wire:click="removeFamily({{ $index }})"
                                    class="bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-md text-sm font-medium transition-colors shadow-sm w-full md:w-auto">
                                    Hapus
                                </button>
                            </div>
                        </div>
                    @endforeach

                    @if(count($families) === 0)
                        <div class="text-center text-gray-400 py-8 italic border-2 border-dashed border-gray-200 rounded-xl">
                            Belum ada anggota keluarga ditambahkan.
                        </div>
                    @endif
                </div>
            </div>

            <!-- Submit Button -->
            <div class="pt-6 border-t mt-6">
                <button type="submit"
                    class="w-full bg-gradient-to-r from-blue-600 to-indigo-700 hover:from-blue-700 hover:to-indigo-800 text-white font-bold py-4 rounded-xl shadow-lg transform transition hover:-translate-y-0.5 focus:outline-none focus:ring-4 focus:ring-blue-300">
                    Simpan Data
                </button>
            </div>
        </form>
    </div>
</div>
