import { useState, useEffect } from 'react';
import * as XLSX from 'xlsx';
import jsPDF from 'jspdf';
import 'jspdf-autotable';
// Pastikan file ./types memiliki definisi: { temperature: number, humidity: number, gas_value: number, ph_value: number, status: string, timestamp: string }
import type { SensorData } from './types';

export default function App() {
  const [sensor, setSensor] = useState<SensorData | null>(null);
  const [reports, setReports] = useState<any[]>([]);
  
  const [formData, setFormData] = useState({
    city_name: '', district_name: '', food_type: '', food_qty: '', time_range: ''
  });
  
  const [photoMBG, setPhotoMBG] = useState<File | null>(null);
  const [photoSchool, setPhotoSchool] = useState<File | null>(null);

  const fetchSensorData = async () => {
    try {
      const res = await fetch('http://localhost:8080/api/sensor/latest');
      if (res.ok) {
        const data = await res.json();
        setSensor(data);
      }
    } catch (err) { 
      console.error("Gagal mengambil data sensor:", err); 
    }
  };

  const fetchReports = async () => {
    try {
      const res = await fetch('http://localhost:8080/api/report/all');
      if (res.ok) {
        const data = await res.json();
        setReports(data || []);
      }
    } catch (err) { 
      console.error("Gagal mengambil laporan:", err); 
    }
  };

  useEffect(() => {
    fetchSensorData();
    fetchReports();
    // Polling data sensor setiap 2 detik
    const interval = setInterval(fetchSensorData, 2000);
    return () => clearInterval(interval);
  }, []);

  const handleSaveReport = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!sensor) return alert('Data sensor belum tersedia!');

    const payload = new FormData();
    payload.append('city_name', formData.city_name);
    payload.append('district_name', formData.district_name);
    payload.append('food_type', formData.food_type);
    payload.append('food_qty', formData.food_qty);
    payload.append('time_range', formData.time_range);
    
    // Data sensor real-time (sesuai reqData di report_handler.go)
    payload.append('gas_value', String(sensor.gas_value));
    payload.append('temperature', String(sensor.temperature));
    payload.append('ph_value', String(sensor.ph_value));
    payload.append('status', sensor.status);

    // File foto ditarik dari state
    if (photoMBG) payload.append('photo_mbg', photoMBG);
    if (photoSchool) payload.append('photo_school', photoSchool);

    try {
      const res = await fetch('http://localhost:8080/api/report/save', {
        method: 'POST',
        body: payload
      });
      
      const result = await res.json(); 
      
      if (res.ok) {
        alert(result.message); // Menampilkan: "Laporan beserta foto berhasil disimpan!"
        
        // Reset form
        setFormData({ city_name: '', district_name: '', food_type: '', food_qty: '', time_range: '' });
        setPhotoMBG(null);
        setPhotoSchool(null);
        
        const fileInputs = document.querySelectorAll('input[type="file"]') as NodeListOf<HTMLInputElement>;
        fileInputs.forEach(input => input.value = '');
        
        fetchReports(); // Segarkan tabel data
      } else {
        alert(`Gagal: ${result.message}`);
      }
    } catch (err) {
      alert('Terjadi kesalahan jaringan/server saat menyimpan laporan.');
    }
  };

  const exportExcel = () => {
    const ws = XLSX.utils.json_to_sheet(reports);
    const wb = XLSX.utils.book_new();
    XLSX.utils.book_append_sheet(wb, ws, "Laporan MBG");
    XLSX.writeFile(wb, "Laporan_MBG.xlsx");
  };

  const exportPDF = () => {
    const doc = new jsPDF();
    doc.text("Laporan Monitoring Nutri-Guard MBG", 14, 15);
    const tableColumn = ["Waktu", "Makanan", "Gas (PPM)", "Suhu (C)", "pH", "Status", "Rentang"];
    const tableRows = reports.map(r => [
      new Date(r.created_at).toLocaleString('id-ID'),
      r.food_type, r.gas_value, r.temperature, r.ph_value, r.status, r.time_range
    ]);
    (doc as any).autoTable({ head: [tableColumn], body: tableRows, startY: 20 });
    doc.save("Laporan_MBG.pdf");
  };

  return (
    <div className="min-h-screen bg-gray-50 p-8 font-sans">
      <div className="max-w-6xl mx-auto space-y-8">
        
        {/* DASHBOARD SENSOR REAL-TIME */}
        <div className="bg-white p-6 rounded-xl shadow-sm text-center">
          <h1 className="text-3xl font-extrabold text-emerald-600 mb-4">Nutri-Guard Box Dashboard</h1>
          <div className="flex justify-center gap-6 text-lg font-bold flex-wrap">
            <p>Suhu: <span className="text-orange-500">{sensor?.temperature || '--'} °C</span></p>
            <p>Kelembapan: <span className="text-blue-500">{sensor?.humidity || '--'} %</span></p>
            <p>Gas: <span className="text-yellow-500">{sensor?.gas_value || '--'} PPM</span></p>
            <p>pH: <span className="text-purple-500">{sensor?.ph_value || '--'}</span></p>
            <p>Status: <span className={sensor?.status === 'BAHAYA' ? 'text-red-500' : 'text-green-500'}>{sensor?.status || 'Menunggu'}</span></p>
          </div>
          {sensor?.timestamp && (
            <p className="text-xs text-gray-400 mt-2">Update Terakhir: {sensor.timestamp}</p>
          )}
        </div>

        {/* FORM INPUT LAPORAN */}
        <div className="bg-white p-8 rounded-xl shadow-sm border border-gray-100">
          <h2 className="text-xl font-bold mb-4">Buat Laporan Baru</h2>
          <form onSubmit={handleSaveReport} className="grid grid-cols-2 gap-4">
            <input required placeholder="Nama Kota" className="border p-2 rounded" value={formData.city_name} onChange={e => setFormData({...formData, city_name: e.target.value})} />
            <input required placeholder="Nama Daerah" className="border p-2 rounded" value={formData.district_name} onChange={e => setFormData({...formData, district_name: e.target.value})} />
            <input required placeholder="Jenis Makanan" className="border p-2 rounded" value={formData.food_type} onChange={e => setFormData({...formData, food_type: e.target.value})} />
            <input required type="number" placeholder="Jumlah Makanan" className="border p-2 rounded" value={formData.food_qty} onChange={e => setFormData({...formData, food_qty: e.target.value})} />
            <input required placeholder="Rentang Waktu (Misal: 08:00 - 10:00)" className="border p-2 rounded" value={formData.time_range} onChange={e => setFormData({...formData, time_range: e.target.value})} />
            
            <div className="col-span-2 flex gap-4 mt-2">
              <div className="w-1/2">
                <label className="block text-sm text-gray-500 mb-1">Foto saat di MBG</label>
                <input type="file" accept="image/*" className="border p-2 rounded w-full text-sm" 
                  onChange={e => setPhotoMBG(e.target.files ? e.target.files[0] : null)} />
              </div>
              <div className="w-1/2">
                <label className="block text-sm text-gray-500 mb-1">Foto sampai di sekolah</label>
                <input type="file" accept="image/*" className="border p-2 rounded w-full text-sm" 
                  onChange={e => setPhotoSchool(e.target.files ? e.target.files[0] : null)} />
              </div>
            </div>
            
            <button type="submit" className="col-span-2 bg-emerald-600 text-white font-bold py-3 rounded hover:bg-emerald-700 transition">
              Simpan Data ke Laporan
            </button>
          </form>
        </div>

        {/* TABEL DATA LAPORAN */}
        <div className="bg-white p-8 rounded-xl shadow-sm border border-gray-100">
          <div className="flex justify-between items-center mb-6">
            <h2 className="text-xl font-bold">Log & Riwayat Laporan</h2>
            <div className="space-x-2">
              <button onClick={exportPDF} className="bg-red-500 text-white px-4 py-2 rounded hover:bg-red-600 font-semibold">⬇ Download PDF</button>
              <button onClick={exportExcel} className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700 font-semibold">⬇ Download Excel</button>
            </div>
          </div>
          
          <div className="overflow-x-auto">
            <table className="w-full text-left border-collapse whitespace-nowrap">
              <thead>
                <tr className="bg-gray-100 text-gray-600">
                  <th className="p-3 border-b">Tanggal & Waktu</th>
                  <th className="p-3 border-b">Lokasi (Kota/Daerah)</th>
                  <th className="p-3 border-b">Makanan (Qty)</th>
                  <th className="p-3 border-b">Gas (PPM)</th>
                  <th className="p-3 border-b">Suhu (C)</th>
                  <th className="p-3 border-b">PH</th>
                  <th className="p-3 border-b">Status</th>
                  <th className="p-3 border-b">Rentang Waktu</th>
                  <th className="p-3 border-b">Bukti Foto</th>
                </tr>
              </thead>
              <tbody>
                {reports.map((r, i) => (
                  <tr key={i} className="hover:bg-gray-50 text-sm">
                    {/* Hati-hati: created_at dari backend formatnya string, mungkin perlu disesuaikan jika ingin format tanggal lokal */}
                    <td className="p-3 border-b">{r.created_at ? new Date(r.created_at).toLocaleString('id-ID') : '-'}</td>
                    <td className="p-3 border-b">{r.city_name} - {r.district_name}</td>
                    <td className="p-3 border-b">{r.food_type} ({r.food_qty})</td>
                    <td className="p-3 border-b">{r.gas_value}</td>
                    <td className="p-3 border-b">{r.temperature}</td>
                    <td className="p-3 border-b">{r.ph_value}</td>
                    <td className={`p-3 border-b font-bold ${r.status === 'BAHAYA' ? 'text-red-500' : 'text-green-600'}`}>
                      {r.status}
                    </td>
                    <td className="p-3 border-b">{r.time_range}</td>
                    <td className="p-3 border-b text-blue-500">
                       {r.photo_mbg && <a href={`http://localhost:8080/uploads/${r.photo_mbg}`} target="_blank" rel="noreferrer" className="block hover:underline">📷 MBG</a>}
                       {r.photo_school && <a href={`http://localhost:8080/uploads/${r.photo_school}`} target="_blank" rel="noreferrer" className="block hover:underline">📷 Sekolah</a>}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {reports.length === 0 && <p className="text-center text-gray-400 mt-4">Belum ada laporan yang disimpan.</p>}
          </div>
        </div>

      </div>
    </div>
  );
}