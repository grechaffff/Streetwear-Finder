import React from "react";
import Hero from "./components/Hero";
import Marquee from "./components/Marquee";
import HowItWorks from "./components/HowItWorks";
import Features from "./components/Features";
import FAQ from "./components/FAQ";
import Footer from "./components/Footer";

export default function App() {
  return (
    <>
      <Hero />
      <Marquee />
      <HowItWorks />
      <Features />
      <FAQ />
      <Footer />
    </>
  );
}
