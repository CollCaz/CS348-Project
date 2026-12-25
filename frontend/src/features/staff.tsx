import { useState, type FormEvent } from "react";
import { createUser, getAmbulances, getUsers, resetUserPassword, updateUser, type StaffUser } from "../api";
import { roleLabels } from "./labels";
import { Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";
import { allocationLabel } from "./fleet";

export function StaffManagement() {
  const [page, setPage] = useState(1);
  const [roleFilter, setRoleFilter] = useState("");
  const [activeFilter, setActiveFilter] = useState("");
  const query = new URLSearchParams({ page: String(page) });
  if (roleFilter) query.set("role", roleFilter);
  if (activeFilter) query.set("active", activeFilter);
  const users = useLoad(() => getUsers(`?${query}`), [query.toString()], 15000);
  const ambulances = useLoad(() => getAmbulances("?limit=100"));
  const [notice, setNotice] = useState("");
  async function change(id: number, patch: Record<string, unknown>) {
    try {
      await updateUser(id, patch);
      users.refresh();
      ambulances.refresh();
      setNotice("تم تحديث الحساب.");
    } catch (error) {
      setNotice(error instanceof Error ? error.message : "تعذّر تحديث الحساب.");
    }
  }
  return (
    <section>
      <h2 className="page-title">حسابات الموظفين والتخصيص</h2>
      <div className="filter-row">
        <label>
          الدور
          <select
            className="form-input"
            value={roleFilter}
            onChange={(event) => {
              setRoleFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="">الكل</option>
            <option value="officer">موظف</option>
            <option value="paramedic">مسعف</option>
            <option value="admin">مدير</option>
          </select>
        </label>
        <label>
          الحالة
          <select
            className="form-input"
            value={activeFilter}
            onChange={(event) => {
              setActiveFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="">الكل</option>
            <option value="true">نشط</option>
            <option value="false">معطل</option>
          </select>
        </label>
      </div>
      {notice && <Notice>{notice}</Notice>}
      <Loading active={users.loading} hasData={users.data !== null} />
      {Boolean(users.error) && <ErrorMessage error={users.error} onRetry={users.refresh} />}
      <Loading active={ambulances.loading} hasData={ambulances.data !== null} />
      {Boolean(ambulances.error) && <ErrorMessage error={ambulances.error} onRetry={ambulances.refresh} />}
      <CreateStaff onCreated={() => users.refresh()} />
      {users.data?.items.length === 0 && <p>لا توجد حسابات تطابق التصفية.</p>}
      <div className="divide-y divide-slate-200">
        {users.data?.items.map((person) => (
          <article className="list-row" key={person.id}>
            <h3 className="font-bold">
              {person.name} · {roleLabels[person.role]}
            </h3>
            <p dir="ltr">
              {person.email} · {person.phone}
            </p>
            <label className="inline-flex items-center gap-2">
              <input
                type="checkbox"
                checked={person.is_active}
                onChange={(event) => change(person.id, { is_active: event.target.checked })}
              />
              حساب نشط
            </label>
            {person.role === "paramedic" && (
              <label className="ms-5">
                المركبة
                <select
                  className="form-input ms-2"
                  value={person.responder?.ambulance?.id ?? ""}
                  onChange={(event) =>
                    change(person.id, {
                      ambulance_id: event.target.value ? Number(event.target.value) : null,
                    })
                  }
                >
                  <option value="">بدون تخصيص</option>
                  {ambulances.data?.items.map((vehicle) => (
                    <option key={vehicle.id} value={vehicle.id}>
                      {vehicle.unit_number} {allocationLabel(vehicle)}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <ResetStaffPassword user={person} />
            <EditStaff user={person} onSaved={() => users.refresh()} />
          </article>
        ))}
      </div>
      {users.data && <PageNav data={users.data} onPage={setPage} />}
    </section>
  );
}

function CreateStaff({ onCreated }: { onCreated: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const data = new FormData(formElement);
    setBusy(true);
    setMessage("");
    try {
      await createUser({
        name: String(data.get("name")),
        email: String(data.get("email")),
        phone: String(data.get("phone")),
        password: String(data.get("password")),
        role: String(data.get("role")) as StaffUser["role"],
      });
      formElement.reset();
      setMessage("تم إنشاء الحساب.");
      onCreated();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر إنشاء الحساب.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="my-4">
      <summary className="cursor-pointer font-semibold">إضافة موظف</summary>
      <form onSubmit={submit} className="form-grid mt-3">
        <label>
          الاسم
          <input required minLength={2} maxLength={100} name="name" className="form-input" />
        </label>
        <label>
          البريد الإلكتروني
          <input required type="email" name="email" className="form-input" />
        </label>
        <label>
          الهاتف
          <input required minLength={3} maxLength={20} name="phone" className="form-input" />
        </label>
        <label>
          كلمة مرور مؤقتة
          <input
            required
            type="password"
            minLength={8}
            maxLength={128}
            name="password"
            className="form-input"
          />
        </label>
        <label>
          الدور
          <select name="role" className="form-input">
            <option value="officer">موظف</option>
            <option value="paramedic">مسعف</option>
            <option value="admin">مدير</option>
          </select>
        </label>
        <button className="action" disabled={busy}>
          إنشاء الحساب
        </button>
      </form>
      {message && <Notice>{message}</Notice>}
    </details>
  );
}

function ResetStaffPassword({ user }: { user: StaffUser }) {
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const data = new FormData(formElement);
    setBusy(true);
    setMessage("");
    try {
      await resetUserPassword(user.id, String(data.get("password")));
      setMessage("تم تغيير كلمة المرور وإبطال الجلسات الحالية.");
      formElement.reset();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تغيير كلمة المرور.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="mt-2">
      <button className="underline" onClick={() => setOpen(!open)}>
        {open ? "إخفاء" : "إعادة تعيين كلمة المرور"}
      </button>
      {open && (
        <form onSubmit={submit} className="form-grid mt-2">
          <label>
            كلمة المرور الجديدة
            <input
              required
              type="password"
              minLength={8}
              maxLength={128}
              name="password"
              className="form-input"
            />
          </label>
          <button disabled={busy} className="action">
            حفظ
          </button>
          {message && <Notice>{message}</Notice>}
        </form>
      )}
    </div>
  );
}

function EditStaff({ user, onSaved }: { user: StaffUser; onSaved: () => void }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setBusy(true);
    setMessage("");
    try {
      await updateUser(user.id, {
        name: data.get("name"),
        email: data.get("email"),
        phone: data.get("phone"),
      });
      setMessage("تم تحديث بيانات الموظف.");
      onSaved();
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "تعذّر تحديث الحساب.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <details className="mt-2">
      <summary className="cursor-pointer underline">تعديل بيانات الحساب</summary>
      <form onSubmit={submit} className="form-grid mt-2">
        <label>
          الاسم
          <input
            required
            minLength={2}
            maxLength={100}
            name="name"
            defaultValue={user.name}
            className="form-input"
          />
        </label>
        <label>
          البريد الإلكتروني
          <input required type="email" name="email" defaultValue={user.email} className="form-input" />
        </label>
        <label>
          الهاتف
          <input
            required
            minLength={3}
            maxLength={20}
            name="phone"
            defaultValue={user.phone}
            className="form-input"
          />
        </label>
        <button disabled={busy} className="action">
          حفظ التعديلات
        </button>
        {message && <Notice>{message}</Notice>}
      </form>
    </details>
  );
}
