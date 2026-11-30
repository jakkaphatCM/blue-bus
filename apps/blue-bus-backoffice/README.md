# deeploy-lab Frontend Starter (Next.js)

Next.js (App Router) + TypeScript + Auth.js (next-auth v5) starter ที่ตั้งค่าตามมาตรฐานทีมครบแล้ว:
โครง feature-folder, pnpm (enforced), husky + commitlint (format ทีม) +
lint-staged, ESLint floor (type-aware strict, jsx-a11y strict, no default
exports, service-layer import seam), Tailwind v4 + cn + cva, TanStack Query (+ axios fetcher), react-hook-form + zod, vitest

## เริ่มใช้งาน

```bash
# ปกติมาจาก: task templates:frontend-next -- <ชื่อโปรเจ็ค>
cd <ชื่อโปรเจ็ค>
git init -b main
pnpm install          # ตัว preinstall guard บังคับ pnpm — npm/yarn จะ fail
git add -A && git commit -m "chore : client :: scaffold from frontend-next-starter"
pnpm test             # ต้องผ่านทั้งหมดตั้งแต่แกะกล่อง
pnpm outdated         # เช็ค drift จากวันที่ template ถูก refresh — อัปเดตเป็น commit แยก
pnpm dev
```

ข้อควรรู้: commit แรกนี้เป็นชุด bootstrap ที่อนุญาตให้ลง `main` ตรงได้ครั้งเดียว
(ตาม git-conventions) หลังจากนั้นทุกงานแตก branch `<type>/<module>-<task>` + MR

## แก้ให้เป็นของโปรเจ็คคุณ

1. `package.json` → เปลี่ยน `name`
2. `index.html` → เปลี่ยน `<title>`
3. route files ใน `src/app/` ต้อง default export ตามที่ Next บังคับ (มี lint carve-out ให้เฉพาะไฟล์เหล่านี้)
4. `src/features/products/` และ `src/features/cart/` เป็น **feature ตัวอย่าง**
   สำหรับดู pattern (isolation, page-level wiring, zod form, feature store) —
   ลบทิ้งแล้วสร้าง feature จริงของคุณตาม skill `frontend-module`
5. `src/app/globals.css` → ปรับ design tokens ตามแบรนด์

## โครงสร้าง (ตาม skill `frontend-module`)

```
src/
├── app/            # Next.js App Router = pages layer ของมาตรฐานเรา (route file บาง ๆ
│                   #   compose features) — ห้ามสร้างโฟลเดอร์ pages/ เด็ดขาด (legacy router)
│                   #   globals.css คือ style entry, layout.tsx คือ entry แทน main.tsx
├── features/{x}/   # api/ components/ hooks/ types/ utils/ store/ + index.ts (barrel)
│                   # ห้าม import ข้าม feature; ภายนอกเข้าผ่าน barrel เท่านั้น (lint บังคับ)
├── service/        # axios singleton (`api`) + interceptors — ทางเดียวที่ออก network
│                   #   auth = next-auth v5 (src/auth.ts): session ถือ token, isomorphic
│                   #   reader + single-flight refresh มีให้แล้ว — เติมจุด SEAM: login endpoint
├── components/     # shared UI (cva)
├── lib/            # shared plain utilities (cn, formatter)
├── types/          # shared types
```

ติดตั้ง skills ชุด FE ในโปรเจ็คนี้ด้วย (`task skills:frontend-module ...` ตาม
README ของ agent-skills) เพื่อให้ Claude/agent ทำงานต่อจากโครงนี้ตามมาตรฐานเดียวกัน
