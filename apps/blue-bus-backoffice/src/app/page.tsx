export function HomePage() {
  return (
    <main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center gap-2 p-6">
      <h1 className="text-2xl font-semibold">Blue Bus Backoffice</h1>
      <p>ระบบจัดการสำหรับผู้ดูแลและพนักงาน</p>
    </main>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
