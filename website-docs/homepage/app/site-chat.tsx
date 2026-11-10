"use client";

import { useEffect } from "react";
import { proAppUrl } from "../../shared/header";
import { mountSiteChat } from "../../shared/site-chat";

export function SiteChat() {
  useEffect(() => {
    void mountSiteChat("homepage", proAppUrl);
  }, []);
  return null;
}
