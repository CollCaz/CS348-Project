import * as L from "leaflet";
import { useEffect, useRef, useState } from "react";
import "leaflet/dist/leaflet.css";
import { type RouteResult } from "../api";

export type CoordinateInput = { latitude: string; longitude: string };

// Reports a failure only while no tile has loaded, so one missing tile does not hide a usable map.
function addTiles(map: L.Map, onFailure: (failed: boolean) => void) {
  let loaded = false;
  L.tileLayer("https://tile.openstreetmap.org/{z}/{x}/{y}.png", {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
  })
    .on("tileload", () => {
      loaded = true;
      onFailure(false);
    })
    .on("tileerror", () => {
      if (!loaded) onFailure(true);
    })
    .addTo(map);
}

function TilesFailed() {
  return (
    <p role="status" className="my-2 rounded bg-amber-50 p-3 text-amber-950">
      تعذّر تحميل الخريطة. اعتمد على الإحداثيات المكتوبة في هذه الصفحة.
    </p>
  );
}

export function IncidentMap({
  coordinates,
  onChange,
}: {
  coordinates: CoordinateInput;
  onChange: (value: CoordinateInput) => void;
}) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  const map = useRef<L.Map | null>(null);
  const marker = useRef<L.Marker | null>(null);
  const change = useRef(onChange);

  useEffect(() => {
    change.current = onChange;
  }, [onChange]);
  useEffect(() => {
    if (!element.current) return;
    const instance = L.map(element.current, { scrollWheelZoom: false }).setView([32.8872, 13.1913], 12);
    addTiles(instance, setTilesFailed);
    instance.on("click", ({ latlng }: L.LeafletMouseEvent) => {
      change.current({ latitude: latlng.lat.toFixed(6), longitude: latlng.lng.toFixed(6) });
    });
    map.current = instance;
    return () => {
      instance.remove();
      map.current = null;
      marker.current = null;
    };
  }, []);

  useEffect(() => {
    const instance = map.current;
    const latitude = Number(coordinates.latitude);
    const longitude = Number(coordinates.longitude);
    const valid =
      coordinates.latitude !== "" &&
      coordinates.longitude !== "" &&
      Number.isFinite(latitude) &&
      Number.isFinite(longitude) &&
      Math.abs(latitude) <= 90 &&
      Math.abs(longitude) <= 180;
    if (!instance || !valid) {
      marker.current?.remove();
      marker.current = null;
      return;
    }
    const point: L.LatLngExpression = [latitude, longitude];
    if (marker.current) marker.current.setLatLng(point);
    else {
      const icon = L.divIcon({
        className: "incident-marker",
        html: "",
        iconSize: [20, 20],
        iconAnchor: [10, 10],
      });
      marker.current = L.marker(point, { icon, draggable: true, autoPan: true }).addTo(instance);
      marker.current.on("dragend", () => {
        const selected = marker.current?.getLatLng();
        if (selected)
          change.current({ latitude: selected.lat.toFixed(6), longitude: selected.lng.toFixed(6) });
      });
    }
    instance.panTo(point);
  }, [coordinates.latitude, coordinates.longitude]);

  return (
    <>
      {tilesFailed && <TilesFailed />}
      <div ref={element} aria-label="خريطة اختيار موقع الحادث" className="incident-map" />
    </>
  );
}

export function ReportLocationMap({ latitude, longitude }: { latitude: number; longitude: number }) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  useEffect(() => {
    if (!element.current) return;
    const instance = L.map(element.current, { scrollWheelZoom: false }).setView([latitude, longitude], 14);
    addTiles(instance, setTilesFailed);
    L.circleMarker([latitude, longitude], { radius: 9, color: "#b91c1c", fillOpacity: 1 })
      .bindTooltip("موقع البلاغ")
      .addTo(instance);
    return () => {
      instance.remove();
    };
  }, [latitude, longitude]);
  return (
    <>
      {tilesFailed && <TilesFailed />}
      <div ref={element} aria-label="خريطة موقع البلاغ" className="incident-map my-3" />
    </>
  );
}

export function AssignmentRouteMap({ route }: { route: RouteResult }) {
  const element = useRef<HTMLDivElement | null>(null);
  const [tilesFailed, setTilesFailed] = useState(false);
  useEffect(() => {
    if (!element.current) return;
    const origin: L.LatLngTuple = [route.origin.latitude, route.origin.longitude];
    const destination: L.LatLngTuple = [route.destination.latitude, route.destination.longitude];
    const instance = L.map(element.current, { scrollWheelZoom: false });
    addTiles(instance, setTilesFailed);
    L.circleMarker(origin, { radius: 8, color: "#0f766e", fillOpacity: 1 })
      .bindTooltip("موقع المركبة")
      .addTo(instance);
    L.circleMarker(destination, { radius: 8, color: "#b91c1c", fillOpacity: 1 })
      .bindTooltip("موقع البلاغ")
      .addTo(instance);
    if (route.available && route.geometry) {
      const points = route.geometry.coordinates.map(
        ([longitude, latitude]) => [latitude, longitude] as L.LatLngTuple,
      );
      if (points.length > 1) L.polyline(points, { color: "#0f766e", weight: 5 }).addTo(instance);
    }
    instance.fitBounds(L.latLngBounds([origin, destination]), { padding: [20, 20], maxZoom: 15 });
    return () => {
      instance.remove();
    };
  }, [route]);
  return (
    <>
      {tilesFailed && <TilesFailed />}
      <div ref={element} aria-label="خريطة المركبة والبلاغ والمسار المتاح" className="incident-map my-3" />
    </>
  );
}
