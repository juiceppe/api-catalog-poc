import { PageHeader } from "@/components/PageHeader";
import { NewApiForm } from "./NewApiForm";

export const metadata = {
  title: "Register a new API · goose-org",
};

export default function NewApiPage() {
  return (
    <div className="max-w-5xl mx-auto px-6 py-10">
      <PageHeader
        title="Register a new API"
        subtitle="Self-service onboarding. Submitting will (in production) scaffold a repo with the catalog-info.yaml below."
      />
      <NewApiForm />
    </div>
  );
}
