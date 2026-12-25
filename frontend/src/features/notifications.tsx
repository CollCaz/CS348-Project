import { useState } from "react";
import { getNotifications, markNotificationRead, type StaffUser } from "../api";
import { roleLabels, notificationLabels } from "./labels";
import { Notice, ErrorMessage, PageNav, Loading, useLoad } from "./shared";

export function StaffTools({ user }: { user: StaffUser }) {
  const [page, setPage] = useState(1);
  const [unreadOnly, setUnreadOnly] = useState(false);
  const query = new URLSearchParams({ page: String(page) });
  if (unreadOnly) query.set("unread", "true");
  const notifications = useLoad(() => getNotifications(`?${query}`), [query.toString()], 15000);
  const [notice, setNotice] = useState("");
  async function mark(id: number) {
    try {
      await markNotificationRead(id);
      notifications.refresh();
    } catch (e) {
      setNotice(e instanceof Error ? e.message : "تعذّر التحديث");
    }
  }
  return (
    <section>
      <h1 className="page-title">الإشعارات</h1>
      <label className="mb-4 inline-flex items-center gap-2">
        <input
          type="checkbox"
          checked={unreadOnly}
          onChange={(event) => {
            setUnreadOnly(event.target.checked);
            setPage(1);
          }}
        />
        غير المقروءة فقط
      </label>
      {notice && <Notice>{notice}</Notice>}
      <Loading active={notifications.loading} hasData={notifications.data !== null} />
      {Boolean(notifications.error) && (
        <ErrorMessage error={notifications.error} onRetry={notifications.refresh} />
      )}
      {notifications.data?.items.map((item) => (
        <article
          className={`list-row flex flex-wrap items-center justify-between gap-3 ${!item.read_at ? "border-teal-300 bg-teal-50/40" : ""}`}
          key={item.id}
        >
          <div>
            <p className="font-semibold">{notificationLabels[item.message] ?? item.message}</p>
            <time className="text-sm text-slate-600" dateTime={item.created_at}>
              {new Date(item.created_at).toLocaleString("ar-LY")}
            </time>
          </div>
          {!item.read_at && (
            <button className="secondary-action" onClick={() => mark(item.id)}>
              تحديد كمقروء
            </button>
          )}
        </article>
      ))}
      {notifications.data?.items.length === 0 && <p>لا توجد إشعارات.</p>}
      {notifications.data && <PageNav data={notifications.data} onPage={setPage} />}
      <p className="mt-8 text-sm text-slate-600">الدور الحالي: {roleLabels[user.role]}</p>
    </section>
  );
}
