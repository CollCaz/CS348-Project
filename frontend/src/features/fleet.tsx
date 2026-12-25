import { useState, type FormEvent } from "react";
import { createAmbulance, getAmbulances, updateAmbulance, type Ambulance } from "../api";
import { Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { LocationUpdate } from "./LocationUpdate";

export const fleetLabels: Record<string, string> = {
  total: "إجمالي المركبات",
  operational: "صالحة للعمل",
  out_of_service: "خارج الخدمة",
  available: "متاحة للإسناد",
  active_assignments: "مهام نشطة",
};

const availabilityReasons: Record<string, string> = {
  out_of_service: "خارج الخدمة",
  unallocated: "غير مخصصة لمسعف",
  inactive: "حساب المسعف معطل",
  off_duty: "المسعف خارج المناوبة",
  missing_location: "لا يوجد موقع مسجل",
  busy: "في مهمة",
};

export function allocationLabel(vehicle: Ambulance) {
  if (vehicle.responder_id !== null) return `(مخصصة لـ ${vehicle.responder_name})`;
  return vehicle.operational_status === "operational" ? "(غير مخصصة)" : "(غير مخصصة، خارج الخدمة)";
}

export function FleetManagement() {
  const [page, setPage] = useState(1);
  const ambulances = useLoad(() => getAmbulances(`?page=${page}`), [page], 15000);
  const [message, setMessage] = useState("");
  async function status(vehicle: Ambulance, value: Ambulance["operational_status"]) {
    try {
      await updateAmbulance(vehicle.id, { operational_status: value });
      ambulances.refresh();
      setMessage("تم تحديث حالة المركبة.");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث المركبة.");
    }
  }
  return (
    <section>
      <h2 className="page-title">إدارة الأسطول</h2>
      {message && <Notice>{message}</Notice>}
      <Loading active={ambulances.loading} hasData={ambulances.data !== null} />
      {Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} onRetry={ambulances.refresh} />}
      <CreateAmbulance onCreated={() => ambulances.refresh()} />
      {ambulances.data?.items.length === 0 && <p>لا توجد مركبات مسجلة.</p>}
      {ambulances.data?.items.map((vehicle) => (
        <article className="list-row" key={vehicle.id}>
          <h3 className="font-bold">
            {vehicle.unit_number} · {vehicle.plate_number}
          </h3>
          <p>
            الحالة التشغيلية: {vehicle.operational_status === "operational" ? "صالحة للعمل" : "خارج الخدمة"} ·{" "}
            {vehicle.available ? "متاحة" : (availabilityReasons[vehicle.reason ?? ""] ?? "غير متاحة")}
          </p>
          <p>المسعف: {vehicle.responder_name ?? "غير مخصص"}</p>
          {vehicle.latitude !== null && vehicle.longitude !== null && (
            <p>
              آخر موقع مسجل: {vehicle.latitude}, {vehicle.longitude}
              {vehicle.location_updated_at && (
                <>
                  {" "}
                  ·{" "}
                  <time dateTime={vehicle.location_updated_at}>
                    {new Date(vehicle.location_updated_at).toLocaleString("ar-LY")}
                  </time>
                </>
              )}
            </p>
          )}
          <label>
            الحالة
            <select
              className="form-input ms-2"
              value={vehicle.operational_status}
              onChange={(event) => status(vehicle, event.target.value as Ambulance["operational_status"])}
            >
              <option value="operational">صالحة للعمل</option>
              <option value="out_of_service">خارج الخدمة</option>
            </select>
          </label>
          <EditAmbulance vehicle={vehicle} onSaved={() => ambulances.refresh()} />
          <LocationUpdate ambulance={vehicle} onUpdated={() => ambulances.refresh()} />
        </article>
      ))}
      {ambulances.data && <PageNav data={ambulances.data} onPage={setPage} />}
    </section>
  );
}

function EditAmbulance({ vehicle, onSaved }: { vehicle: Ambulance; onSaved: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setBusy(true);
    setMessage("");
    try {
      await updateAmbulance(vehicle.id, {
        unit_number: String(data.get("unit_number")),
        plate_number: String(data.get("plate_number")),
      });
      setMessage("تم تحديث المركبة.");
      onSaved();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث المركبة.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="mt-3">
      <summary className="cursor-pointer underline">تعديل بيانات المركبة</summary>
      <form onSubmit={submit} className="form-grid mt-2">
        <label>
          رقم الوحدة
          <input
            required
            maxLength={30}
            name="unit_number"
            defaultValue={vehicle.unit_number}
            className="form-input"
          />
        </label>
        <label>
          رقم اللوحة
          <input
            required
            maxLength={30}
            name="plate_number"
            defaultValue={vehicle.plate_number}
            className="form-input"
          />
        </label>
        <button className="action" disabled={busy}>
          حفظ
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}

function CreateAmbulance({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    setBusy(true);
    setMessage("");
    try {
      await createAmbulance({
        unit_number: String(form.get("unit_number")),
        plate_number: String(form.get("plate_number")),
      });
      formElement.reset();
      setMessage("تمت إضافة المركبة.");
      onCreated();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّرت إضافة المركبة.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="my-4">
      <summary className="cursor-pointer font-semibold">إضافة مركبة</summary>
      <form onSubmit={submit} className="form-grid mt-3">
        <label>
          رقم الوحدة
          <input required maxLength={30} name="unit_number" className="form-input" />
        </label>
        <label>
          رقم اللوحة
          <input required maxLength={30} name="plate_number" className="form-input" />
        </label>
        <button className="action" disabled={busy}>
          إضافة
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}
