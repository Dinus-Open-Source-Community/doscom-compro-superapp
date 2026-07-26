# Draft Schema Roles dan Permission RBAC

Dokumen ini adalah draft finalisasi awal untuk schema `roles` dan daftar `permissions` setelah RBAC lama direfactor menjadi database-driven.

Prinsip utama:

- Role disimpan di database.
- Route dan use case internal mengecek permission, bukan role string.
- Permission public tidak perlu disimpan karena endpoint public cukup tidak memakai middleware authorization.
- Rule berbasis data resource tetap berada di policy layer, bukan dipaksa masuk ke tabel permission.

## Schema Roles

Schema `roles` sebaiknya tidak hanya menyimpan nama role dan level. Karena banyak policy lama membutuhkan group dan division, metadata tersebut lebih baik disimpan di database agar tidak kembali hard-coded di kode.

```sql
CREATE TABLE IF NOT EXISTS roles (
  id SERIAL PRIMARY KEY,
  key VARCHAR(50) NOT NULL UNIQUE,
  name VARCHAR(100) NOT NULL,
  group_name VARCHAR(50) NOT NULL,
  division VARCHAR(50),
  level INTEGER NOT NULL CHECK (level IN (1, 2, 3)),
  description TEXT,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Penjelasan Kolom

| Kolom | Fungsi |
|---|---|
| `id` | Primary key role, dipakai oleh `users.role_id` dan `role_permissions.role_id`. |
| `key` | Identifier stabil untuk role, misalnya `super_admin`, `koor_pemro`, `pemro_anggota`. |
| `name` | Nama display role, misalnya `Super Admin`, `Koordinator Pemrograman`. |
| `group_name` | Pengganti alias lama seperti `admin`, `koor`, dan `pengurus`. |
| `division` | Divisi role, dipakai untuk policy same-division. Nullable untuk role yang tidak terikat divisi tertentu. |
| `level` | Hierarki role. Semakin kecil berarti semakin tinggi. |
| `description` | Deskripsi role. |
| `is_active` | Menonaktifkan role tanpa menghapus data historis. |
| `created_at` | Waktu role dibuat. |
| `updated_at` | Waktu role diperbarui. |

### Data Roles Awal

| Key | Name | Group | Division | Level |
|---|---|---|---|---|
| `super_admin` | `Super Admin` | `admin` | `NULL` | 1 |
| `bph` | `BPH` | `koor` | `bph` | 2 |
| `koor_pemro` | `Koordinator Pemrograman` | `koor` | `pemro` | 2 |
| `koor_jaringan` | `Koordinator Jaringan` | `koor` | `jaringan` | 2 |
| `koor_data` | `Koordinator Data` | `koor` | `data` | 2 |
| `koor_medcrev` | `Koordinator Media Creative` | `koor` | `medcrev` | 2 |
| `pemro_anggota` | `Anggota Pemrograman` | `pengurus` | `pemro` | 3 |
| `jaringan_anggota` | `Anggota Jaringan` | `pengurus` | `jaringan` | 3 |
| `data_anggota` | `Anggota Data` | `pengurus` | `data` | 3 |
| `medcrev_anggota` | `Anggota Media Creative` | `pengurus` | `medcrev` | 3 |
| `bph_anggota` | `Anggota BPH` | `pengurus` | `bph` | 3 |

## Schema Permissions

```sql
CREATE TABLE IF NOT EXISTS permissions (
  id SERIAL PRIMARY KEY,
  key VARCHAR(150) NOT NULL UNIQUE,
  description TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Format Permission Key

Gunakan format:

```txt
resource:action
resource:action:scope
```

Gunakan `resource:action` untuk permission umum.

Gunakan `resource:action:scope` hanya jika scope benar-benar membedakan izin akses di level use case, misalnya `self`, `division`, atau `any`.

## Schema Role Permissions

```sql
CREATE TABLE IF NOT EXISTS role_permissions (
  role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id INTEGER NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);
```

## Daftar Permission Final

Permission public seperti `blog:read:public`, `work:read:public`, `gallery:read:public`, dan `pengurus:read:public` tidak dimasukkan ke database. Endpoint public cukup tidak memakai middleware authorization.

### Authenticated Base

Permission ini diberikan ke user yang sudah login sesuai kebutuhan fitur profil pribadi.

| Permission | Keterangan |
|---|---|
| `user:read:self` | Melihat data user sendiri. |
| `user:update:self` | Mengubah data profil user sendiri. |
| `user:change_password:self` | Mengubah password sendiri. |
| `pengurus:read:self` | Melihat data pengurus milik user sendiri. |
| `pengurus:create:self` | Membuat profil pengurus untuk user sendiri. |
| `pengurus:update:self` | Mengubah profil pengurus milik user sendiri. |

### Blog

| Permission | Keterangan |
|---|---|
| `blog:read:admin` | Melihat daftar/detail blog di dashboard admin. |
| `blog:create` | Membuat blog. |
| `blog:update` | Mengubah konten blog. |
| `blog:delete` | Menghapus blog. |
| `blog:set_status` | Mengubah status blog. Status yang boleh dipilih tetap dicek di policy. |

### Gallery

| Permission | Keterangan |
|---|---|
| `gallery:create` | Upload atau membuat item gallery. |
| `gallery:delete` | Menghapus item gallery. |

### Work

| Permission | Keterangan |
|---|---|
| `work:read:admin` | Melihat daftar/detail work di dashboard admin. |
| `work:create` | Membuat work. |
| `work:update` | Mengubah konten work. |
| `work:delete` | Menghapus work. Status yang boleh dihapus tetap dicek di policy. |
| `work:moderate_status` | Moderasi status work, misalnya publish, reject, atau unpublish. |

### Pengurus

| Permission | Keterangan |
|---|---|
| `pengurus:read:division` | Melihat data pengurus dalam divisi sendiri. |
| `pengurus:read:any` | Melihat data pengurus semua divisi. |
| `pengurus:create:division` | Membuat data pengurus untuk divisi sendiri. |
| `pengurus:create:any` | Membuat data pengurus untuk divisi mana pun. |
| `pengurus:update:division` | Mengubah data pengurus dalam divisi sendiri. Detail field dan level tetap dicek di policy. |
| `pengurus:update:any` | Mengubah data pengurus semua divisi. Detail field tetap dicek di policy. |
| `pengurus:delete:division` | Menghapus data pengurus dalam divisi sendiri. Level target tetap dicek di policy. |
| `pengurus:delete:any` | Menghapus data pengurus semua divisi. Level target tetap dicek di policy. |

### User Management

| Permission | Keterangan |
|---|---|
| `user:read:division` | Melihat user dalam divisi sendiri. |
| `user:read:any` | Melihat semua user. |
| `user:create:division` | Membuat user untuk divisi sendiri. Role target biasanya auto-assign anggota divisi. |
| `user:create:any` | Membuat user dengan role apa pun sesuai policy. |
| `user:update:division` | Mengubah user dalam divisi sendiri. Level target tetap dicek di policy. |
| `user:update:any` | Mengubah user semua divisi. Level target tetap dicek di policy. |
| `user:delete:division` | Menghapus user dalam divisi sendiri. Level target tetap dicek di policy. |
| `user:delete:any` | Menghapus user semua divisi. Level target tetap dicek di policy. |
| `user:create_super_admin` | Membuat user Super Admin. |
| `user:read_super_admin` | Melihat daftar Super Admin. |
| `user:change_password:any` | Mengubah password user lain melalui fitur admin. |

### Upload

Upload sebaiknya tidak terlalu longgar karena file bisa dipakai oleh resource lain. Jika upload tetap punya endpoint sendiri, permission yang lebih aman adalah:

| Permission | Keterangan |
|---|---|
| `upload:create` | Upload file. |
| `upload:read:own` | Melihat file yang diupload sendiri. |
| `upload:read:any` | Melihat semua file upload. |
| `upload:delete:own` | Menghapus file sendiri jika belum terikat resource lain. |
| `upload:delete:any` | Menghapus file apa pun. |

## Mapping Permission Awal per Role

Mapping ini adalah draft awal dan masih perlu kamu validasi berdasarkan kebutuhan bisnis.

### Super Admin

```txt
user:read:self
user:update:self
user:change_password:self
pengurus:read:self
pengurus:create:self
pengurus:update:self
blog:read:admin
blog:create
blog:update
blog:delete
blog:set_status
gallery:create
gallery:delete
work:read:admin
work:create
work:update
work:delete
work:moderate_status
pengurus:read:any
pengurus:create:any
pengurus:update:any
pengurus:delete:any
user:read:any
user:create:any
user:update:any
user:delete:any
user:create_super_admin
user:read_super_admin
user:change_password:any
upload:create
upload:read:any
upload:delete:any
```

### BPH

```txt
user:read:self
user:update:self
user:change_password:self
pengurus:read:self
pengurus:create:self
pengurus:update:self
work:read:admin
work:create
work:moderate_status
work:delete
pengurus:read:division
pengurus:create:division
pengurus:update:division
pengurus:delete:division
user:read:division
user:create:division
user:update:division
user:delete:division
upload:create
upload:read:own
upload:delete:own
```

### Koor Media Creative

```txt
user:read:self
user:update:self
user:change_password:self
pengurus:read:self
pengurus:create:self
pengurus:update:self
blog:read:admin
blog:create
blog:update
blog:delete
blog:set_status
gallery:create
gallery:delete
work:read:admin
work:create
work:update
work:delete
pengurus:read:division
pengurus:create:division
pengurus:update:division
pengurus:delete:division
user:read:division
user:create:division
user:update:division
user:delete:division
upload:create
upload:read:own
upload:delete:own
```

### Koor Pemrograman, Koor Jaringan, Koor Data

```txt
user:read:self
user:update:self
user:change_password:self
pengurus:read:self
pengurus:create:self
pengurus:update:self
work:read:admin
work:create
work:update
work:delete
pengurus:read:division
pengurus:create:division
pengurus:update:division
pengurus:delete:division
user:read:division
user:create:division
user:update:division
user:delete:division
upload:create
upload:read:own
upload:delete:own
```

### Anggota Pengurus

Berlaku untuk:

- `pemro_anggota`
- `jaringan_anggota`
- `data_anggota`
- `medcrev_anggota`
- `bph_anggota`

```txt
user:read:self
user:update:self
user:change_password:self
pengurus:read:self
pengurus:create:self
pengurus:update:self
upload:create
upload:read:own
upload:delete:own
```

## Rule Yang Tetap di Resource Policy

Permission di atas belum menggantikan policy lama. Rule berikut tetap perlu ditulis sebagai policy function:

| Rule | Alasan |
|---|---|
| Same division check | Bergantung pada actor dan target resource. |
| Self ownership check | Bergantung pada `user_id` actor dan owner resource. |
| Role level comparison | Bergantung pada level actor dan target. |
| Position harus sesuai division | Validasi bisnis domain pengurus. |
| Editable fields pengurus | Bergantung pada group role dan apakah target adalah diri sendiri. |
| Blog status allowed values | Beda berdasarkan role/group. |
| Work status transition | Bergantung pada current status dan target status. |
| Work delete status rule | Bergantung pada status resource. |
| Auto assign role | Bergantung pada role/division actor saat membuat user. |
