<?php

date_default_timezone_set('Asia/Jakarta');

// Izinkan akses dari mana saja (CORS) biar gak error pas dipanggil Flutter/Frontend
header("Content-Type: application/json");
header("Access-Control-Allow-Origin: *");
header("Access-Control-Allow-Methods: GET, POST");

// Ambil config host Redis dari Environment Variable (Docker)
// Kalau gak ada settingan (misal jalan lokal tanpa docker), default ke localhost
$redis_host = getenv('REDIS_HOST') ?: 'redis_db';
$redis_port = 6379;

try {
    // Koneksi ke Redis
    $redis = new Redis();
    // Timeout 2 detik biar gak loading lama kalau error
    $redis->connect($redis_host, $redis_port, 2); 
} catch (Exception $e) {
    // Kalau gagal konek, kasih respon JSON error
    http_response_code(500);
    echo json_encode([
        "status" => "error", 
        "message" => "Gagal konek ke Redis. Pastikan container Redis jalan.",
        "debug" => $e->getMessage()
    ]);
    exit();
}

$method = $_SERVER['REQUEST_METHOD'];

// --- LOGIKA UTAMA ---

if ($method === 'GET') {
    // FUNGSI 1: BACA LOG
    // 'app_logs' adalah nama key/laci penyimpanan di Redis
    // 0, -1 artinya ambil semua item dari awal sampai akhir
    $logs = $redis->lRange('app_logs', 0, -1);
    
    echo json_encode([
        "service" => "Notification Service (Native PHP)",
        "total_logs" => count($logs),
        "data" => $logs
    ]);

} elseif ($method === 'POST') {
    // FUNGSI 2: TULIS LOG BARU
    // Ambil data JSON yang dikirim user
    $inputJSON = file_get_contents('php://input');
    $input = json_decode($inputJSON, true);
    
    if (isset($input['message'])) {
        // Format log: [Waktu] - Pesan
        $logMsg = date('Y-m-d H:i:s') . " - " . $input['message'];
        
        // Simpan ke Redis (RPUSH = Right Push / Masukin dari kanan/bawah list)
        $redis->rPush('app_logs', $logMsg);
        
        echo json_encode([
            "status" => "success", 
            "message" => "Log aktivitas berhasil disimpan",
            "saved_data" => $logMsg
        ]);
    } else {
        http_response_code(400); // Bad Request
        echo json_encode(["status" => "error", "message" => "Parameter 'message' wajib ada"]);
    }
} else {
    echo json_encode(["message" => "Method tidak didukung, pakai GET atau POST"]);
}
?>