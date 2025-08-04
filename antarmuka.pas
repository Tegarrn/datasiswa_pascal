program AntarmukaSiswa;

uses Crt, Dos; // Gunakan unit Crt untuk ClrScr dan Dos untuk Exec

var
  pilihan: char;
  nisn, nama, alamat, namaOrtu, commandString: string;

begin
  repeat
    ClrScr; // Bersihkan layar
    writeln('======================================');
    writeln('   PROGRAM DATA SISWA (PASCAL + GO)   ');
    writeln('======================================');
    writeln('1. Tambah Data Siswa');
    writeln('2. Tampilkan Semua Data Siswa');
    writeln('3. Keluar');
    write('Pilih menu (1/2/3): ');
    readln(pilihan);

    case pilihan of
      '1':
        begin
          ClrScr;
          writeln('--- FORM TAMBAH DATA ---');
          write('Masukkan NISN: ');
          readln(nisn);
          write('Masukkan Nama Lengkap: ');
          readln(nama);
          write('Masukkan Alamat: ');
          readln(alamat);
          write('Masukkan Nama Orang Tua: ');
          readln(namaOrtu);

          // Gabungkan menjadi satu perintah untuk dieksekusi
          // Penting: Ganti spasi pada input dengan underscore agar tidak merusak argumen
          // Ini adalah batasan sederhana dari metode ini.
          // Atau, kita bisa mengapit tiap argumen dengan tanda kutip.
          commandString := 'dataservice.exe add "' + nisn + '" "' + nama + '" "' + alamat + '" "' + namaOrtu + '"';

          writeln;
          writeln('Menjalankan perintah: ', commandString);

          // Jalankan program Go dengan perintah 'add'
          Exec('cmd.exe', '/C ' + commandString);

          writeln;
          writeln('Tekan Enter untuk kembali ke menu...');
          readln;
        end;

      '2':
        begin
          ClrScr;
          // Jalankan program Go dengan perintah 'view'
          Exec('cmd.exe', '/C dataservice.exe view');

          writeln;
          writeln('Tekan Enter untuk kembali ke menu...');
          readln;
        end;

      '3':
        writeln('Terima kasih!');

      else
        writeln('Pilihan tidak valid!');
        readln;
    end;

  until pilihan = '3';
end.