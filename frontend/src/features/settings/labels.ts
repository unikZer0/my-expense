const laoNavigation: Record<string, string> = { '/income':'ລາຍຮັບ', '/dashboard':'ພາບລວມ', '/expenses':'ຄ່າໃຊ້ຈ່າຍ', '/categories':'ໝວດໝູ່', '/reports':'ລາຍງານ', '/profile':'ໂປຣໄຟລ໌', '/settings':'ການຕັ້ງຄ່າ', '/budgets':'ງົບປະມານ', '/recurring-expenses':'ຄ່າໃຊ້ຈ່າຍປະຈຳ' };
const thaiNavigation: Record<string, string> = {
  '/income': 'รายรับ',
  '/dashboard': 'ภาพรวม', '/expenses': 'ค่าใช้จ่าย', '/categories': 'หมวดหมู่', '/reports': 'รายงาน', '/profile': 'โปรไฟล์', '/settings': 'การตั้งค่า', '/budgets': 'งบประมาณ', '/recurring-expenses': 'ค่าใช้จ่ายประจำ',
};
export function navigationLabel(path: string, fallback: string, language: string) { return language === 'lo' ? laoNavigation[path] ?? fallback : language === 'th' ? thaiNavigation[path] ?? fallback : fallback; }
export const settingsLabels = {
  en: {
    title: 'Your everyday defaults', description: 'Set the preferences that make tracking feel natural.', notice: 'Preferences are saved to your account. Existing transaction amounts and currencies stay unchanged.',
    regional: 'Regional preferences', stored: 'Saved to your account', demo: 'Session preview', currency: 'Default currency', currencyHelp: 'Used as the default for future expenses. Past expenses keep their original currency and amount.',
    timezone: 'Timezone', timezoneHelp: 'Enter an IANA timezone such as Asia/Bangkok. This preference is available for report date boundaries.', language: 'Language', languageHelp: 'The application supports English, Thai, and Lao. Your saved language applies across all pages.', format: 'Date format',
    save: 'Save preferences', saving: 'Saving…', discard: 'Discard changes', loading: 'Loading your preferences…', retry: 'Try again', preview: 'Your saved format', previewHelp: 'Formatting examples only; this does not convert existing expenses.', date: 'Date', time: 'Local time', amount: 'Example amount',
    sample: 'Financial sample screens remain in THB and Asia/Bangkok until their APIs are connected. Your saved defaults do not convert or rewrite their amounts.', connected: 'Make it feel connected', connectedHelp: 'Manage Google and LINE sign-in separately from your expense bot connections.', manage: 'Manage connected accounts in Profile →',
  },
  th: {
    title: 'ค่าเริ่มต้นในแบบของคุณ', description: 'ตั้งค่าการใช้งานให้เหมาะกับชีวิตประจำวัน', notice: 'บันทึกการตั้งค่าในบัญชีของคุณ โดยไม่เปลี่ยนยอดเงินหรือสกุลเงินของรายการเดิม',
    regional: 'การตั้งค่าภูมิภาค', stored: 'บันทึกในบัญชี', demo: 'ตัวอย่างในเซสชัน', currency: 'สกุลเงินเริ่มต้น', currencyHelp: 'ใช้เป็นค่าเริ่มต้นสำหรับรายการใหม่ รายการเดิมยังคงยอดเงินและสกุลเงินเดิม',
    timezone: 'เขตเวลา', timezoneHelp: 'ใช้ชื่อเขตเวลา IANA เช่น Asia/Bangkok เพื่อกำหนดขอบเขตวันที่ของรายงาน', language: 'ภาษา', languageHelp: 'ทุกหน้ารองรับภาษาไทย ลาว และอังกฤษ ภาษาที่บันทึกจะใช้ทั่วทั้งแอป', format: 'รูปแบบวันที่',
    save: 'บันทึกการตั้งค่า', saving: 'กำลังบันทึก…', discard: 'ยกเลิกการเปลี่ยนแปลง', loading: 'กำลังโหลดการตั้งค่า…', retry: 'ลองอีกครั้ง', preview: 'ตัวอย่างรูปแบบที่บันทึก', previewHelp: 'เป็นเพียงตัวอย่างการแสดงผล ไม่ได้แปลงสกุลเงินของรายการเดิม', date: 'วันที่', time: 'เวลาท้องถิ่น', amount: 'ยอดเงินตัวอย่าง',
    sample: 'หน้าข้อมูลตัวอย่างยังใช้ THB และ Asia/Bangkok จนกว่าจะเชื่อม API การเปลี่ยนค่าเริ่มต้นไม่แปลงหรือแก้ยอดเงินในรายการเดิม', connected: 'เชื่อมต่อบัญชีของคุณ', connectedHelp: 'จัดการบัญชี Google และ LINE Login แยกจากการเชื่อมต่อบอตบันทึกค่าใช้จ่าย', manage: 'จัดการบัญชีที่เชื่อมต่อในโปรไฟล์ →',
  },
} as const;
