from fastapi import FastAPI, HTTPException, Depends
from pydantic import BaseModel
from sqlalchemy import create_engine, Column, Integer, String, Float, Text, DateTime 
from sqlalchemy.ext.declarative import declarative_base
from sqlalchemy.orm import sessionmaker, Session
import os
import time 
from datetime import datetime


# --- 1. CONFIG DATABASE (MySQL) ---
DB_URL = f"mysql+pymysql://{os.getenv('DB_USER')}:{os.getenv('DB_PASSWORD')}@{os.getenv('DB_HOST')}/{os.getenv('DB_NAME')}"

# --- LOGIKA RETRY CONNECTION (Jurus Anti Crash) ---
# Python bakal nyoba konek terus setiap 5 detik sampai MySQL siap.
engine = None
while True:
    try:
        print("⏳ Mencoba konek ke MySQL...")
        engine = create_engine(DB_URL)
        # Coba koneksi beneran
        connection = engine.connect()
        connection.close()
        print("✅ Berhasil konek ke MySQL!")
        break
    except Exception as e:
        print("❌ Database belum siap. Retrying in 5 seconds...")
        time.sleep(5)

SessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=engine)
Base = declarative_base()

# --- 2. MODEL DATABASE (Tabel) ---
class Application(Base):
    __tablename__ = "applications"

    id = Column(Integer, primary_key=True, index=True)
    user_id = Column(String(100), index=True)
    scholarship_id = Column(Integer, index=True)
    scholarship_title = Column(String(200)) 
    created_at = Column(DateTime, default=datetime.utcnow)
    gpa = Column(Float)
    cv_url = Column(String(255))
    status = Column(String(50), default="Pending")

# Create Table otomatis
Base.metadata.create_all(bind=engine)

# Dependency
def get_db():
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()

# --- 3. SCHEMAS ---
class ApplicationCreate(BaseModel):
    user_id: str
    scholarship_id: int
    scholarship_title: str
    gpa: float
    cv_url: str

class ApplicationUpdateStatus(BaseModel):
    status: str

# --- 4. MAIN APP ---
app = FastAPI()

@app.get("/")
def read_root():
    return {"message": "Application Service is running via Python FastAPI"}

# --- CRUD ENDPOINTS ---
@app.post("/applications")
def create_application(application: ApplicationCreate, db: Session = Depends(get_db)):
    # --- CEK APAKAH SUDAH PERNAH LAMAR? ---
    existing_app = db.query(Application).filter(
        Application.user_id == application.user_id,
        Application.scholarship_id == application.scholarship_id
    ).first()

    if existing_app:
        raise HTTPException(status_code=400, detail="Anda sudah melamar beasiswa ini sebelumnya!")

    db_app = Application(
        user_id=application.user_id,
        scholarship_id=application.scholarship_id,
        scholarship_title=application.scholarship_title,
        gpa=application.gpa,
        cv_url=application.cv_url
    )
    db.add(db_app)
    db.commit()
    db.refresh(db_app)
    return {"message": "Pengajuan berhasil dikirim!", "data": db_app}

@app.get("/applications")
def get_all_applications(db: Session = Depends(get_db)):
    return db.query(Application).all()

@app.get("/applications/user/{user_id}")
def get_user_applications(user_id: str, db: Session = Depends(get_db)):
    apps = db.query(Application).filter(Application.user_id == user_id).all()
    return apps

@app.put("/applications/{app_id}/status")
def update_status(app_id: int, status_update: ApplicationUpdateStatus, db: Session = Depends(get_db)):
    db_app = db.query(Application).filter(Application.id == app_id).first()
    if not db_app:
        raise HTTPException(status_code=404, detail="Pengajuan tidak ditemukan")
    
    db_app.status = status_update.status
    db.commit()
    db.refresh(db_app)
    return {"message": "Status berhasil diupdate", "data": db_app}