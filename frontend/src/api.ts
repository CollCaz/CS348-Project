export type ApiError = {
  code: string;
  message: string;
  fields?: Record<string, string>;
};

export class ApiRequestError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly code: string,
    readonly fields?: Record<string, string>,
  ) {
    super(message);
  }
}

type ErrorResponse = {
  error?: {
    code?: unknown;
    message?: unknown;
    fields?: unknown;
  };
};

export const sessionExpiredEvent = "session-expired";

const errorMessages: Record<string, string> = {
  validation_error: "تحقق من البيانات المدخلة.",
  unauthenticated: "يلزم تسجيل الدخول.",
  invalid_credentials: "البريد الإلكتروني أو كلمة المرور غير صحيحة.",
  forbidden: "لا تملك صلاحية تنفيذ هذا الإجراء.",
  invalid_origin: "رُفض الطلب لأن عنوان الموقع لا يطابق إعدادات الخادم.",
  not_found: "العنصر المطلوب غير موجود.",
  conflict: "يتعارض الطلب مع الحالة الحالية أو مع بيانات مسجلة. حدّث الصفحة وتحقق ثم أعد المحاولة.",
  rate_limited: "عدد الطلبات كبير. انتظر دقيقة ثم أعد المحاولة.",
  internal_error: "حدث خطأ في الخادم. حاول مرة أخرى لاحقًا.",
  service_unavailable: "الخدمة غير متاحة حاليًا. حاول مرة أخرى لاحقًا.",
};

const phoneMessage = "رقم الهاتف: من 3 إلى 20 خانة، أرقام مع + أو مسافات أو شرطات فقط.";
const passwordMessage = "من 8 إلى 128 حرفًا، ولا يمكن أن تكون مسافات فقط.";
const fieldMessages: Record<string, string> = {
  contact_phone: phoneMessage,
  phone: phoneMessage,
  category: "النوع: اختر قيمة من القائمة.",
  priority: "الأولوية: اختر قيمة من القائمة.",
  role: "الدور: اختر قيمة من القائمة.",
  status: "الحالة: اختر قيمة من القائمة.",
  operational_status: "الحالة التشغيلية: اختر قيمة من القائمة.",
  blood_group: "الفصيلة: اختر قيمة من القائمة.",
  ambulance_id: "المركبة: اختر قيمة من القائمة.",
  description: "الوصف: من 5 إلى 2000 حرف.",
  hospital: "المستشفى: من 1 إلى 150 حرفًا.",
  name: "الاسم: من 2 إلى 100 حرف.",
  email: "البريد الإلكتروني: أدخل عنوانًا صحيحًا.",
  unit_number: "رقم الوحدة: من 1 إلى 30 خانة.",
  plate_number: "رقم اللوحة: من 1 إلى 30 خانة.",
  latitude: "خط العرض: رقم من -90 إلى 90.",
  longitude: "خط الطول: رقم من -180 إلى 180.",
  "location.latitude": "خط العرض: رقم من -90 إلى 90.",
  "location.longitude": "خط الطول: رقم من -180 إلى 180.",
  "location.address": "العنوان: 300 حرف كحد أقصى.",
  password: `كلمة المرور: ${passwordMessage}`,
  new_password: `كلمة المرور الجديدة: ${passwordMessage}`,
  current_password: "كلمة المرور الحالية غير صحيحة.",
};

// The API sends English codes and field names. Unknown fields keep the general message.
function arabicMessage(code: unknown, fields?: Record<string, string>) {
  const details = Object.keys(fields ?? {}).flatMap((field) => fieldMessages[field] ?? []);
  const general = (typeof code === "string" && errorMessages[code]) || "تعذّر إكمال الطلب. حاول مرة أخرى.";
  return [general, ...details].join(" ");
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, {
      ...init,
      credentials: "same-origin",
      headers: {
        Accept: "application/json",
        ...init?.headers,
      },
    });
  } catch (reason) {
    if (reason instanceof Error && reason.name === "AbortError") throw reason;
    throw new ApiRequestError("تعذّر الاتصال بالخادم. تحقق من الاتصال ثم أعد المحاولة.", 0, "network_error");
  }

  if (!response.ok) {
    if (response.status === 401) window.dispatchEvent(new Event(sessionExpiredEvent));
    let error: ErrorResponse = {};
    try {
      error = (await response.json()) as ErrorResponse;
    } catch {
      // Use a safe message when the server response is missing or invalid.
    }

    const fields =
      error.error?.fields &&
      typeof error.error.fields === "object" &&
      !Array.isArray(error.error.fields)
        ? (error.error.fields as Record<string, string>)
        : undefined;

    throw new ApiRequestError(
      arabicMessage(error.error?.code, fields),
      response.status,
      typeof error.error?.code === "string" ? error.error.code : "request_failed",
      fields,
    );
  }

  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

export type Health = { status: "ok" };

export function getHealth(signal?: AbortSignal) {
  return request<Health>("/api/health", { signal });
}

export type StaffUser = {
  id: number;
  name: string;
  email: string;
  phone: string;
  role: "admin" | "officer" | "paramedic";
  is_active: boolean;
  responder?: {
    id: number;
    duty_status: "on_duty" | "off_duty";
    ambulance: { id: number; unit_number: string } | null;
  } | null;
};

export function getCurrentUser(signal?: AbortSignal) {
  return request<StaffUser>("/api/auth/me", { signal });
}

export function login(email: string, password: string) {
  return request<StaffUser>("/api/auth/login", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
  });
}

export type Page<T> = { items: T[]; page: number; limit: number; total: number };
export type ReportStatus = "pending" | "reviewed" | "assigned" | "en_route" | "arrived" | "completed" | "cancelled";
export type Category = "traffic_accident" | "medical_emergency" | "injury" | "other";
export type Priority = "low" | "medium" | "high" | "critical";
export type Location = { latitude: number; longitude: number; source: "gps" | "manual"; accuracy?: number | null; address?: string | null };
export type Report = {
  id: number; reference: string; category: Category; status: ReportStatus; priority: Priority | null;
  created_at: string; updated_at: string; contact_phone?: string; description?: string;
  location?: Location; reviewed_by?: number | null; reviewed_at?: string | null;
  history?: { status: ReportStatus; changed_by: number | null; created_at: string }[];
  active_assignment?: Assignment | null;
};
export type Assignment = {
  id: number; report_id: number; ambulance_id: number; responder_id: number; assigned_by: number;
  status: "active" | "completed" | "cancelled"; assigned_at: string; ended_at: string | null;
  report_status: ReportStatus; unit_number: string; responder_name: string;
};
export type Candidate = {
  ambulance_id: number; unit_number: string; responder_id: number; responder_name: string;
  distance_meters: number; estimated_duration_seconds: number | null;
};
export type Ambulance = {
  id: number; unit_number: string; plate_number: string; operational_status: "operational" | "out_of_service";
  latitude: number | null; longitude: number | null; location_updated_at: string | null;
  responder_id: number | null; responder_name: string | null; available: boolean; reason: string | null;
};
export type Donation = {
  id: number; blood_group: string; hospital: string; contact_phone: string;
  description: string; status: "open" | "closed"; created_at: string;
};
export type Notification = {
  id: number; report_id: number | null; message: string; read_at: string | null; created_at: string;
};
export type Dashboard = {
  reports: Record<ReportStatus, number>;
  fleet: { total: number; operational: number; out_of_service: number; available: number; active_assignments: number };
};
export type AuditEvent = { id: number; user_id: number; action: string; entity_type: string; entity_id: number; created_at: string };

export function getReports(query = "") { return request<Page<Report>>(`/api/reports${query}`); }
export function getReport(id: number) { return request<Report>(`/api/reports/${id}`); }
export type ReportUpdate = Partial<{ contact_phone: string; category: Category; description: string; priority: Priority; location: Location }>;
export function updateReport(id: number, input: ReportUpdate) {
  return request<Report>(`/api/reports/${id}`, json("PATCH", input));
}
export function reviewReport(id: number, category: Category, priority: Priority) {
  return request<Report>(`/api/reports/${id}/review`, json("POST", { category, priority }));
}
export function cancelReport(id: number) { return request<Report>(`/api/reports/${id}/cancel`, json("POST", {})); }
export function getCandidates(id: number) {
  return request<{ ranking_method: "travel_time" | "distance"; candidates: Candidate[] }>(`/api/reports/${id}/candidates`);
}
export function assignAmbulance(id: number, ambulance_id: number) {
  return request<Assignment>(`/api/reports/${id}/assignments`, json("POST", { ambulance_id }));
}
export function getAssignments(query = "") { return request<Page<Assignment>>(`/api/assignments${query}`); }
export function progressAssignment(id: number, status: "en_route" | "arrived" | "completed") {
  return request<Assignment>(`/api/assignments/${id}/progress`, json("POST", { status }));
}
export function cancelAssignment(id: number) { return request<Assignment>(`/api/assignments/${id}/cancel`, json("POST", {})); }
export type RouteResult = {
  available: boolean;
  origin: { latitude: number; longitude: number };
  origin_updated_at: string;
  destination: { latitude: number; longitude: number };
  geometry: { type: "LineString"; coordinates: [number, number][] } | null;
  distance_meters: number | null;
  estimated_duration_seconds: number | null;
  reason?: string;
};
export function getRoute(id: number) { return request<RouteResult>(`/api/assignments/${id}/route`); }
export function getUsers(query = "") { return request<Page<StaffUser>>(`/api/users${query}`); }
export function createUser(input: { name: string; email: string; phone: string; password: string; role: StaffUser["role"] }) {
  return request<StaffUser>("/api/users", json("POST", input));
}
export function updateUser(id: number, input: Record<string, unknown>) { return request<StaffUser>(`/api/users/${id}`, json("PATCH", input)); }
export function resetUserPassword(id: number, new_password: string) {
  return request<void>(`/api/users/${id}/reset-password`, json("POST", { new_password }));
}
export function getAmbulances(query = "") { return request<Page<Ambulance>>(`/api/ambulances${query}`); }
export function createAmbulance(input: { unit_number: string; plate_number: string; operational_status?: Ambulance["operational_status"] }) {
  return request<Ambulance>("/api/ambulances", json("POST", input));
}
export function updateAmbulance(id: number, input: Record<string, string>) {
  return request<Ambulance>(`/api/ambulances/${id}`, json("PATCH", input));
}
export function updateAmbulanceLocation(id: number, latitude: number, longitude: number) {
  return request<Ambulance>(`/api/ambulances/${id}/location`, json("PUT", { latitude, longitude }));
}
export function setDuty(duty_status: "on_duty" | "off_duty") {
  return request<StaffUser["responder"]>("/api/responders/me/duty", json("PUT", { duty_status }));
}
export function getDonations(admin = false, query = "") {
  return request<Page<Donation>>(`${admin ? "/api/admin/donations" : "/api/donations"}${query}`);
}
export function createDonation(input: Omit<Donation, "id" | "status" | "created_at">) {
  return request<Donation>("/api/donations", json("POST", input));
}
export function updateDonation(id: number, input: Partial<Donation>) {
  return request<Donation>(`/api/donations/${id}`, json("PATCH", input));
}
export function getNotifications(query = "") { return request<Page<Notification>>(`/api/notifications${query}`); }
export function markNotificationRead(id: number) { return request<Notification>(`/api/notifications/${id}/read`, json("PATCH", {})); }
export function getDashboard() { return request<Dashboard>("/api/admin/dashboard"); }
export function getAuditLogs(query = "") { return request<Page<AuditEvent>>(`/api/admin/audit-logs${query}`); }

export function submitReport(input: { contact_phone: string; category: Category; description: string; location: Location }) {
  return request<{ reference: string; status: ReportStatus; created_at: string }>("/api/reports", json("POST", input));
}
export function trackReport(reference: string, signal?: AbortSignal) {
  return request<{ reference: string; status: ReportStatus; created_at: string; updated_at: string }>(
    `/api/tracking/${encodeURIComponent(reference)}`, { signal },
  );
}
export function logout() { return request<void>("/api/auth/logout", json("POST", {})); }
export function changePassword(current_password: string, new_password: string) {
  return request<{ status: "ok" }>("/api/auth/change-password", json("POST", { current_password, new_password }));
}

function json(method: string, body: unknown): RequestInit {
  return { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) };
}
