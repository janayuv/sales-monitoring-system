import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Building2, ImagePlus, Save, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { CompanyApi } from "@/lib/ipc";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

const profileSchema = z.object({
  company_name: z.string(),
  legal_name: z.string(),
  gstin: z
    .string()
    .refine((v) => v.trim() === "" || /^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]$/i.test(v.trim()), {
      message: "GSTIN must be 15 valid alphanumeric characters",
    }),
  pan: z
    .string()
    .refine((v) => v.trim() === "" || /^[A-Z]{5}[0-9]{4}[A-Z]$/i.test(v.trim()), {
      message: "PAN must be 10 characters (e.g. AAAAA0000A)",
    }),
  address1: z.string(),
  address2: z.string(),
  location: z.string(),
  pincode: z.string().refine((v) => v.trim() === "" || /^[0-9]{6}$/.test(v.trim()), {
    message: "Pincode must be 6 digits",
  }),
  state_code: z.string().refine((v) => v.trim() === "" || /^[0-9]{2}$/.test(v.trim()), {
    message: "State code must be 2 digits (e.g. 33)",
  }),
  phone: z.string(),
  email: z.string().refine((v) => v.trim() === "" || v.includes("@"), {
    message: "Email must contain @",
  }),
});

type ProfileFormValues = z.infer<typeof profileSchema>;

export function CompanyProfilePage() {
  const [logo, setLogo] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const form = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: {
      company_name: "",
      legal_name: "",
      gstin: "",
      pan: "",
      address1: "",
      address2: "",
      location: "",
      pincode: "",
      state_code: "",
      phone: "",
      email: "",
    },
  });

  useEffect(() => {
    CompanyApi.getProfile()
      .then((p) => {
        form.reset({
          company_name: p.company_name ?? "",
          legal_name: p.legal_name ?? "",
          gstin: p.gstin ?? "",
          pan: p.pan ?? "",
          address1: p.address1 ?? "",
          address2: p.address2 ?? "",
          location: p.location ?? "",
          pincode: p.pincode ?? "",
          state_code: p.state_code ?? "",
          phone: p.phone ?? "",
          email: p.email ?? "",
        });
        setLogo(p.logo ?? null);
      })
      .catch((err) => toast.error(err instanceof Error ? err.message : String(err)));
  }, [form]);

  const handlePickLogo = async () => {
    try {
      const dataUrl = await CompanyApi.pickLogoAsDataURL();
      if (dataUrl) {
        setLogo(dataUrl);
        toast.success("Logo loaded (remember to click Save Profile)");
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    }
  };

  const onSubmit = async (vals: ProfileFormValues) => {
    setSaving(true);
    try {
      const orNull = (v: string) => (v.trim() === "" ? null : v.trim());
      await CompanyApi.saveProfile({
        id: 1,
        company_name: orNull(vals.company_name),
        legal_name: orNull(vals.legal_name),
        gstin: orNull(vals.gstin.toUpperCase()),
        pan: orNull(vals.pan.toUpperCase()),
        address1: orNull(vals.address1),
        address2: orNull(vals.address2),
        location: orNull(vals.location),
        pincode: orNull(vals.pincode),
        state_code: orNull(vals.state_code),
        phone: orNull(vals.phone),
        email: orNull(vals.email),
        logo,
      });
      toast.success("Company profile saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="max-w-4xl space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-bold text-slate-100 flex items-center gap-2">
            <Building2 className="w-5 h-5 text-amber-400" /> Company Settings & GST Profile
          </h1>
          <p className="text-xs text-slate-400 mt-1">
            Issuing seller identity embedded across printed Credit/Debit Notes, exports, and audit certificates.
          </p>
        </div>
      </div>

      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Identity, Tax Registration & Branding</CardTitle>
            <CardDescription>All fields are optional; format and checksum validation applies when populated.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-5">
            <div className="flex items-center gap-4 p-4 rounded-xl bg-slate-950 border border-slate-800">
              <div className="w-20 h-20 rounded-lg border border-slate-700 bg-slate-900 flex items-center justify-center overflow-hidden">
                {logo ? (
                  <img src={logo} alt="Company Logo" className="w-full h-full object-contain" />
                ) : (
                  <Building2 className="w-7 h-7 text-slate-600" />
                )}
              </div>
              <div className="space-y-2">
                <div className="text-xs font-semibold text-slate-200">Company Logo</div>
                <div className="flex gap-2">
                  <Button type="button" size="sm" variant="secondary" onClick={() => void handlePickLogo()}>
                    <ImagePlus className="w-3.5 h-3.5" /> Choose Logo
                  </Button>
                  {logo && (
                    <Button type="button" size="sm" variant="outline" onClick={() => setLogo(null)}>
                      <Trash2 className="w-3.5 h-3.5" /> Remove
                    </Button>
                  )}
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">Company Trade Name</label>
                <Input {...form.register("company_name")} placeholder="Sales Monitoring India Pvt Ltd" />
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">Registered Legal Name</label>
                <Input {...form.register("legal_name")} placeholder="Official MCA legal name" />
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">GSTIN</label>
                <Input {...form.register("gstin")} className="uppercase font-mono" placeholder="33AAACH2364M1ZM" />
                {form.formState.errors.gstin && (
                  <p className="text-rose-400">{form.formState.errors.gstin.message}</p>
                )}
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">PAN</label>
                <Input {...form.register("pan")} className="uppercase font-mono" placeholder="AAACH2364M" />
                {form.formState.errors.pan && <p className="text-rose-400">{form.formState.errors.pan.message}</p>}
              </div>
              <div className="space-y-1 md:col-span-2">
                <label className="font-semibold text-slate-300">Address Line 1</label>
                <Input {...form.register("address1")} />
              </div>
              <div className="space-y-1 md:col-span-2">
                <label className="font-semibold text-slate-300">Address Line 2</label>
                <Input {...form.register("address2")} />
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">City / Location</label>
                <Input {...form.register("location")} />
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">Pincode</label>
                <Input {...form.register("pincode")} className="font-mono" placeholder="600001" />
                {form.formState.errors.pincode && (
                  <p className="text-rose-400">{form.formState.errors.pincode.message}</p>
                )}
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">GST State Code</label>
                <Input {...form.register("state_code")} className="font-mono" placeholder="33" />
                {form.formState.errors.state_code && (
                  <p className="text-rose-400">{form.formState.errors.state_code.message}</p>
                )}
              </div>
              <div className="space-y-1">
                <label className="font-semibold text-slate-300">Phone</label>
                <Input {...form.register("phone")} className="font-mono" />
              </div>
              <div className="space-y-1 md:col-span-2">
                <label className="font-semibold text-slate-300">Official Email</label>
                <Input {...form.register("email")} />
                {form.formState.errors.email && (
                  <p className="text-rose-400">{form.formState.errors.email.message}</p>
                )}
              </div>
            </div>

            <div className="flex justify-end pt-2">
              <Button type="submit" disabled={saving}>
                <Save className="w-4 h-4" />
                {saving ? "Saving..." : "Save Company Profile"}
              </Button>
            </div>
          </CardContent>
        </Card>
      </form>
    </div>
  );
}
