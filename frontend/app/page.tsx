import Dashboard from "@/components/DashbordUi";
import Navbar from "@/components/NavbarUi";

export default function Home() {
  return (
    <main>
      <div className="flex flex-col">
        <Navbar />
        <Dashboard />
      </div>
    </main>
  );
}
