const express = require("express");
const mongoose = require("mongoose");
const bodyParser = require("body-parser");
const bcrypt = require("bcryptjs");
const jwt = require("jsonwebtoken");
const cors = require("cors");

const app = express();
const PORT = 3001;
const JWT_SECRET = "kuncirahasiauas123";

// Middleware
app.use(cors());
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

// --- KONEKSI DATABASE (MongoDB) ---
// Perhatikan: 'mongo_db' adalah nama service di docker-compose nanti
const MONGO_URI = process.env.MONGO_URI || "mongodb://mongo_db:27017/auth_db";

mongoose
  .connect(MONGO_URI, { useNewUrlParser: true, useUnifiedTopology: true })
  .then(() => console.log("✅ MongoDB Connected (Auth Service)"))
  .catch((err) => console.error("❌ MongoDB Connection Error:", err));

// --- SCHEMA DATABASE (User Model) ---
const UserSchema = new mongoose.Schema({
  username: { type: String, required: true, unique: true },
  password: { type: String, required: true },
  role: { type: String, default: "mahasiswa" }, // mahasiswa / admin
});
const User = mongoose.model("User", UserSchema);

// --- ROUTES (Endpoint) ---

// 1. Test Route (Cek service hidup/mati)
app.get("/", (req, res) => {
  res.json({ message: "Auth Service is running via Node.js" });
});

// 2. Register
app.post("/register", async (req, res) => {
  try {
    console.log("📥 Menerima Request Register:", req.body);

    // 1. Ambil 'role' juga dari request body
    const { username, password, role } = req.body;

    if (!username || !password) {
      return res
        .status(400)
        .json({ message: "Username dan Password wajib diisi!" });
    }

    const existingUser = await User.findOne({ username });
    if (existingUser)
      return res.status(400).json({ message: "Username sudah dipakai" });

    const hashedPassword = await bcrypt.hash(password, 10);

    // 2. Masukkan role ke database
    // Kalau user gak ngisi role, default ke 'mahasiswa'
    const newUser = new User({
      username,
      password: hashedPassword,
      role: role || "mahasiswa",
    });

    await newUser.save();

    console.log(
      `✅ User Berhasil Dibuat: ${username} dengan role: ${newUser.role}`
    );
    res.status(201).json({ message: "Registrasi berhasil, silakan login" });
  } catch (error) {
    console.error("❌ Error Register:", error.message);
    res.status(500).json({ error: error.message });
  }
});

// 3. Login
app.post("/login", async (req, res) => {
  try {
    console.log("📥 Menerima Request Login:", req.body); // Debug Log
    const { username, password } = req.body;

    const user = await User.findOne({ username });
    if (!user) return res.status(400).json({ message: "User tidak ditemukan" });

    const isMatch = await bcrypt.compare(password, user.password);
    if (!isMatch) return res.status(400).json({ message: "Password salah" });

    const token = jwt.sign({ id: user._id, role: user.role }, JWT_SECRET, {
      expiresIn: "1h",
    });

    res.json({
      message: "Login berhasil",
      token: token,
      user: { username: user.username, role: user.role },
    });
  } catch (error) {
    res.status(500).json({ error: error.message });
  }
});

// Jalankan Server
app.listen(PORT, () => {
  console.log(`🚀 Auth Service running on port ${PORT}`);
});
