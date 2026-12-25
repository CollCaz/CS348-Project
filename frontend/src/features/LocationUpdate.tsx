import { useState, type FormEvent } from "react";
import { updateAmbulanceLocation } from "../api";
import { Notice } from "./shared";

export function LocationUpdate({
  ambulance,
  onUpdated,
}: {
  ambulance: { id: number; unit_number: string };
  onUpdated?: () => void;
}) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [locating, setLocating] = useState(false);
  const [latitude, setLatitude] = useState("");
  const [longitude, setLongitude] = useState("");
  function locateMe() {
    if (!navigator.geolocation) {
      setMessage("هذا المتصفح لا يوفر تحديد الموقع. أدخل الإحداثيات يدويًا.");
      return;
    }
    setLocating(true);
    setMessage("");
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        setLatitude(coords.latitude.toFixed(6));
        setLongitude(coords.longitude.toFixed(6));
        setLocating(false);
      },
      (reason) => {
        setMessage(
          reason.code === reason.PERMISSION_DENIED
            ? "لم يُسمح باستخدام الموقع. فعّل الإذن أو أدخل الإحداثيات يدويًا."
            : reason.code === reason.POSITION_UNAVAILABLE
              ? "تعذّر تحديد الموقع الحالي. أدخل الإحداثيات يدويًا."
              : "انتهت مهلة تحديد الموقع. حاول مجددًا أو أدخل الإحداثيات يدويًا.",
        );
        setLocating(false);
      },
      { enableHighAccuracy: true, timeout: 10000, maximumAge: 0 },
    );
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setMessage("");
    try {
      await updateAmbulanceLocation(ambulance.id, Number(latitude), Number(longitude));
      setMessage("تم تحديث موقع المركبة.");
      setLatitude("");
      setLongitude("");
      onUpdated?.();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث الموقع.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="my-5">
      <summary className="cursor-pointer font-semibold">تحديث موقع {ambulance.unit_number}</summary>
      <p className="my-2">استخدم GPS أو أدخل آخر موقع معروف يدويًا.</p>
      <button
        type="button"
        className="mb-2 rounded border border-slate-400 px-3 py-2 underline disabled:opacity-60"
        disabled={locating}
        onClick={locateMe}
      >
        {locating ? "جارٍ تحديد الموقع…" : "استخدام موقعي الحالي"}
      </button>
      <form onSubmit={submit} className="form-grid">
        <label>
          خط العرض
          <input
            required
            type="number"
            min="-90"
            max="90"
            step="any"
            name="latitude"
            value={latitude}
            onChange={(event) => setLatitude(event.target.value)}
            className="form-input"
          />
        </label>
        <label>
          خط الطول
          <input
            required
            type="number"
            min="-180"
            max="180"
            step="any"
            name="longitude"
            value={longitude}
            onChange={(event) => setLongitude(event.target.value)}
            className="form-input"
          />
        </label>
        <button disabled={busy} className="action">
          حفظ الموقع
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}
