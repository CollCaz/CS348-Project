import { type Category, type Priority } from "../api";

export const categories: Category[] = ["traffic_accident", "medical_emergency", "injury", "other"];
export const priorities: Priority[] = ["low", "medium", "high", "critical"];
export const statusLabels: Record<string, string> = {
  pending: "قيد المراجعة",
  reviewed: "تمت المراجعة",
  assigned: "تم الإسناد",
  en_route: "في الطريق",
  arrived: "وصلت الفرقة",
  completed: "مكتمل",
  cancelled: "ملغي",
};
export const categoryLabels: Record<Category, string> = {
  traffic_accident: "حادث مروري",
  medical_emergency: "حالة طبية طارئة",
  injury: "إصابة",
  other: "أخرى",
};
export const roleLabels = { admin: "مدير", officer: "موظف", paramedic: "مسعف" };
export const priorityLabels: Record<Priority, string> = {
  low: "منخفضة",
  medium: "متوسطة",
  high: "عالية",
  critical: "حرجة",
};
export const notificationLabels: Record<string, string> = {
  "New report": "بلاغ جديد",
  "New assignment": "مهمة إسعاف جديدة",
  "Assignment cancelled": "تم إلغاء الإسناد",
};
