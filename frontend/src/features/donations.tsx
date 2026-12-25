import { useState, type FormEvent } from "react";
import { createDonation, getDonations, updateDonation, type Donation } from "../api";
import { Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";

export function DonationManagement() {
  const [page, setPage] = useState(1);
  const donations = useLoad(() => getDonations(true, `?page=${page}`), [page], 15000);
  const [message, setMessage] = useState("");
  async function closeOrOpen(item: Donation) {
    try {
      await updateDonation(item.id, { status: item.status === "open" ? "closed" : "open" });
      donations.refresh();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث الطلب.");
    }
  }
  return (
    <section>
      <h2 className="page-title">طلبات التبرع بالدم</h2>
      {message && <Notice>{message}</Notice>}
      <Loading active={donations.loading} hasData={donations.data !== null} />
      {Boolean(donations.error) && <ErrorMessage error={donations.error} onRetry={donations.refresh} />}
      <CreateDonation onCreated={() => donations.refresh()} />
      {donations.data?.items.length === 0 && <p>لا توجد طلبات مسجلة.</p>}
      {donations.data?.items.map((item) => (
        <article className="list-row" key={item.id}>
          <h3 className="font-bold">
            {item.blood_group} · {item.hospital}
          </h3>
          <p>{item.description}</p>
          <p dir="ltr">{item.contact_phone}</p>
          <p>الحالة: {item.status === "open" ? "مفتوح" : "مغلق"}</p>
          <button className="underline" onClick={() => closeOrOpen(item)}>
            {item.status === "open" ? "إغلاق الطلب" : "إعادة فتح الطلب"}
          </button>
          <EditDonation item={item} onSaved={() => donations.refresh()} />
        </article>
      ))}
      {donations.data && <PageNav data={donations.data} onPage={setPage} />}
    </section>
  );
}

function EditDonation({ item, onSaved }: { item: Donation; onSaved: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setBusy(true);
    setMessage("");
    try {
      await updateDonation(item.id, {
        blood_group: String(data.get("blood_group")),
        hospital: String(data.get("hospital")),
        contact_phone: String(data.get("contact_phone")),
        description: String(data.get("description")),
      });
      setMessage("تم تحديث الطلب.");
      onSaved();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث الطلب.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="mt-3">
      <summary className="cursor-pointer underline">تعديل الطلب</summary>
      <form onSubmit={submit} className="form-grid mt-2">
        <label>
          الفصيلة
          <select name="blood_group" defaultValue={item.blood_group} className="form-input">
            {["O+", "O-", "A+", "A-", "B+", "B-", "AB+", "AB-"].map((group) => (
              <option key={group}>{group}</option>
            ))}
          </select>
        </label>
        <label>
          المستشفى
          <input
            required
            maxLength={150}
            name="hospital"
            defaultValue={item.hospital}
            className="form-input"
          />
        </label>
        <label>
          هاتف التواصل
          <input
            required
            minLength={3}
            maxLength={20}
            name="contact_phone"
            defaultValue={item.contact_phone}
            className="form-input"
          />
        </label>
        <label>
          الوصف
          <textarea
            required
            minLength={5}
            maxLength={2000}
            name="description"
            defaultValue={item.description}
            className="form-input"
          />
        </label>
        <button disabled={busy} className="action">
          حفظ
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}

function CreateDonation({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    setBusy(true);
    setMessage("");
    try {
      await createDonation({
        blood_group: String(form.get("blood_group")),
        hospital: String(form.get("hospital")),
        contact_phone: String(form.get("contact_phone")),
        description: String(form.get("description")),
      });
      formElement.reset();
      setMessage("تم نشر طلب التبرع.");
      onCreated();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر إنشاء الطلب.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="my-4">
      <summary className="cursor-pointer font-semibold">إضافة طلب تبرع</summary>
      <form onSubmit={submit} className="form-grid mt-3">
        <label>
          الفصيلة
          <select name="blood_group" className="form-input">
            {["O+", "O-", "A+", "A-", "B+", "B-", "AB+", "AB-"].map((group) => (
              <option key={group}>{group}</option>
            ))}
          </select>
        </label>
        <label>
          المستشفى
          <input required maxLength={150} name="hospital" className="form-input" />
        </label>
        <label>
          هاتف التواصل
          <input required minLength={3} maxLength={20} name="contact_phone" className="form-input" />
        </label>
        <label>
          الوصف
          <textarea required minLength={5} maxLength={2000} name="description" className="form-input" />
        </label>
        <button className="action" disabled={busy}>
          نشر الطلب
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}
