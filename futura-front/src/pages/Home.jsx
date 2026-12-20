import React, { useState, useEffect } from 'react';
import { 
  Mail, Phone, MapPin, Linkedin, Instagram, 
  Calendar, Users, Clock, Gift 
} from 'lucide-react';
import useInView from '../hooks/useInView';
import ModalLastEvent from '../components/modals/ModalLastEvent';
import ModalLocation from '../components/modals/ModalLocation';
import axios from 'axios';
import {API_URL, capitalize} from '../utils/utils';
import styles from './Home.module.css';
import BirthdaysPanel from './BirthdaysPanel';

export default function HomePage() {
  const [isLogoAnimated, setIsLogoAnimated] = useState(false);
  const [lastEvent, setLastEvent] = useState(null);
  const [loadingEvent, setLoadingEvent] = useState(true);
  const [openEventModal, setOpenEventModal] = useState(false);
  const [openLocationModal, setOpenLocationModal] = useState(false);
  const [selectedLocation, setSelectedLocation] = useState(null);
  const [currentImageIndex, setCurrentImageIndex] = useState(0);

  const fetchLatestEvent = async () => {
    try {
      const response = await axios.get(`${API_URL}events/get_latest`);
      setLastEvent(response.data);
      setLoadingEvent(false);
    } catch (err) {
      console.error('Ошибка загрузки событий:', err);
    } 
  };

  useEffect(() => {
    const loadEvent = async () => {
      try {
        await fetchLatestEvent();
      } catch (error) {
        console.error('Failed to fetch latest event:', error);
      } finally {
        setLoadingEvent(false);
      }
    };

    loadEvent();

    const timer = setTimeout(() => {
      setIsLogoAnimated(true);
    }, 300);
    
    return () => clearTimeout(timer);
  }, []);

  const restaurants = [
    {
      id: 1,
      name: "Проспект Мира",
      image: "pm.jpg",
      images: [
        "lists/rest1/foto1.jpg",
        "lists/rest1/foto2.jpg",
        "lists/rest1/foto3.jpg",
      ],
      description: "Круглосуточный РЕТРО-ФУТУРИЗМ с полноценным баром и авторской кухней. МУЗЫКАЛЬНЫЕ ВЕЧЕРА, ШЕФ-СТОЛ, VIP-КОМНАТЫ..",
      address: "Москва,Проспект Мира, 36с1",
      phone: "+7 (495) 145-88-89",
      hours: "Круглосуточно"
    },
    {
      id: 2,
      name: "Никольская",
      image: "n.jpg",
      images: [
        "lists/rest2/foto1.jpg",
        "lists/rest2/foto2.jpg",
        "lists/rest2/foto3.jpg",
      ],
      description: "Коктейльный лаундж-проект с эстетикой музыкальных баров, наполненный винтажом, искусством и футуризмом.",
      address: "Москва, Никольская улица, 19-21/1",
      phone: "+7 (495) 111-00-19",
      hours: "ВС-ЧТ 12:00 - 02:00 | ПТ-СБ 12:00 - 04:00"
    },
    {
      id: 3,
      name: "Страстной",
      image: "st.jpg",
      images: [
        "lists/rest3/foto1.jpg",
        "lists/rest3/foto2.jpg",
        "lists/rest3/foto3.jpg",
      ],
      description: "Театральный ретрофутуризм в историческом здании в центре столицы, где технологии завтрашнего дня сочетаются с визуальной эстетикой прошлого.",
      address: "Москва, Страстной бульвар, 6с1",
      phone: "+7 (495) 145 9325",
      hours: "ВС-ЧТ 12:00 - 02:00 | ПТ-СБ 12:00 - 04:00"
    }
  ];

  const keyContacts = [
    {
      id: 1,
      name: "Нечаев Игорь Вячеславович",
      position: "Операционный директор / Управляющий",
      location: "Futura Никольская",
      phone: "+7 (999) 142-18-54",
    },
    {
      id: 2,
      name: "Бикташев Даниил Ринатович",
      position: "Управляющий",
      location: "Futura Страстной",
      phone: "+7 (999) 163-95-65",
    },
    {
      id: 3,
      name: "Гусейнова Элиза Мехмановна",
      position: "Управляющая",
      location: "Futura пр. Мира",
      phone: "+7 (995) 155-74-24",
    },
  ];

  const handleOpenLocation = (location) => {
    setSelectedLocation(location);
    setCurrentImageIndex(0);
    setOpenLocationModal(true);
  };

  const [headerRef, headerInView] = useInView({ threshold: 0.1 });
  const [restaurantsRef, restaurantsInView] = useInView({ threshold: 0.1 });
  const [restaurantsTitleRef, restaurantsTitleInView] = useInView({ threshold: 0.1, triggerOnce: true });
  const [eventRef, eventInView] = useInView({ threshold: 0.1 });
  const [eventTitleRef, eventTitleInView] = useInView({ threshold: 0.1, triggerOnce: true });
  const [contactsRef, contactsInView] = useInView({ threshold: 0.1 });
  const [contactsTitleRef, contactsTitleInView] = useInView({ threshold: 0.1, triggerOnce: true });

  return (
    <div className={styles.homepage}>
      {/* <button 
        className={styles.floatingButton}
        onClick={() => setShowBirthdays(!showBirthdays)}
        aria-label="Ближайшие дни рождения"
      >
        <Gift size={24} />
        <span className={styles.badge}>{upcomingBirthdays.length}</span>
      </button> */}

      {/* Шапка */}
      <div ref={headerRef} className={`${styles.header} ${headerInView ? styles.visible : ''}`}>
        <header>
          <h1 className={styles.title}>HP Futura Employees</h1>
          <div className={`${styles.logo} ${isLogoAnimated ? styles.animated : ''}`}>
            <img src="/logo.svg" alt="HP Futura Logo" />
          </div>
        </header>
      </div>

      {/* Секция ресторанов */}
      <div ref={restaurantsRef} className={`${styles.restaurantsSection} ${restaurantsInView ? styles.visible : ''}`}>
        <section className={styles.section}>
          <h2 ref={restaurantsTitleRef} className={`${styles.sectionTitle} ${restaurantsTitleInView ? styles.visible : ''}`}>
            Наши проекты
          </h2>
          
          <div className={styles.restaurantsGrid}>
            {restaurants.map((restaurant, index) => {
              return (
                <div 
                  key={restaurant.id}
                  className={`${styles.restaurantCard} ${restaurantsInView ? styles.visible : ''}`}
                  style={{ animationDelay: `${index * 0.15}s` }}
                  onClick={() => handleOpenLocation(restaurant)}
                >
                  <div className={styles.restaurantImage}>
                    <img src={restaurant.image} alt={restaurant.name} />
                  </div>
                  <div className={styles.restaurantInfo}>
                    <h3>{restaurant.name}</h3>
                    <p className={styles.description}>{restaurant.description}</p>
                    <div className={styles.details}>
                      <div className={styles.detail}>
                        <MapPin size={16} className={styles.icon} />
                        <span>{restaurant.address}</span>
                      </div>
                      <div className={styles.detail}>
                        <Phone size={16} className={styles.icon} />
                        <span>{restaurant.phone}</span>
                      </div>
                      <div className={styles.detail}>
                        <Clock size={16} className={styles.icon} />
                        <span>{restaurant.hours}</span>
                      </div>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      </div>

      {/* Секция последнего события */}
      <div ref={eventRef} className={`${styles.eventSection} ${eventInView ? styles.visible : ''}`}>
        <section className={styles.section}>
          <h2 ref={eventTitleRef} className={`${styles.sectionTitle} ${eventTitleInView ? styles.visible : ''}`}>
            Последнее событие
          </h2>
          
          {loadingEvent ? (
            <div className={styles.loadingSpinner}>
              <div className={styles.spinner}></div>
            </div>
          ) : lastEvent ? (
            <div 
              className={styles.eventCardHorizontal}
              onClick={() => setOpenEventModal(true)}
            >
              <div className={styles.eventContent}>
                <div className={styles.eventMainInfo}>
                  <h3>{lastEvent.name}</h3>
                </div>
                
                <div className={styles.eventDetails}>
                  <div className={styles.eventDetail}>
                    <Calendar size={18} className={styles.icon} />
                    <span>
                      {new Date(lastEvent.date_start).toLocaleDateString('ru-RU', {
                        day: 'numeric',
                        month: 'long',
                        year: 'numeric'
                      })}
                    </span>
                  </div>
                  
                  {lastEvent.location_name && (
                    <div className={styles.eventDetail}>
                      <MapPin size={18} className={styles.icon} />
                      <span>{capitalize(lastEvent.location_name)}</span>
                    </div>
                  )}
                </div>
              </div>
              
              <button 
                className={styles.learnMoreBtn}
                onClick={(e) => {
                  e.stopPropagation();
                  setOpenEventModal(true);
                }}
              >
                Подробнее
              </button>
            </div>
          ) : (
            <p className={styles.noEvents}>Нет данных о последнем событии</p>
          )}
        </section>
      </div>

      {/* Секция контактов */}
      <div ref={contactsRef} className={`${styles.contactsSection} ${contactsInView ? styles.visible : ''}`}>
        <section className={styles.section}>
          <h2 ref={contactsTitleRef} className={`${styles.sectionTitle} ${contactsTitleInView ? styles.visible : ''}`}>
            Основные контакты
          </h2>
          
          <div className={styles.contactsGrid}>
            {keyContacts.map((contact, index) => {
              return (
                <div 
                  key={contact.id}
                  className={`${styles.contactCard} ${contactsInView ? styles.visible : ''}`}
                  style={{ animationDelay: `${index * 0.15}s` }}
                >
                  <div className={styles.contactInfo}>
                    <h3>{contact.name}</h3>
                    <p className={styles.position}>{contact.position}</p>
                    <p className={styles.location}>{contact.location}</p>
                    
                    <div className={styles.contactDetails}>
                      <div className={styles.detail}>
                        <Phone size={16} className={styles.icon} />
                        <a href={`tel:${contact.phone.replace(/\s+/g, '')}`}>
                          {contact.phone}
                        </a>
                      </div>
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      </div>

      {/* Модальные окна */}
      <ModalLastEvent
        open={openEventModal}
        onClose={() => setOpenEventModal(false)}
        event={lastEvent}
      />
      
      <ModalLocation
        open={openLocationModal}
        onClose={() => setOpenLocationModal(false)}
        location={selectedLocation}
        currentImageIndex={currentImageIndex}
      />
      <BirthdaysPanel />
    </div>
  );
}
